package catalog

import (
	"database/sql"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/VeryComplexAndLongName/AgentGate/internal/deepseek"
	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
	_ "modernc.org/sqlite"
)

type workspace struct {
	ID            int64  `json:"id"`
	Path          string `json:"path"`
	Agent         string `json:"agent"`
	EditorTrusted bool   `json:"editorTrusted"`
}

type agent struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Available bool   `json:"available"`
}

func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec("CREATE TABLE IF NOT EXISTS workspaces(id INTEGER PRIMARY KEY AUTOINCREMENT, path TEXT NOT NULL, agent TEXT NOT NULL, path_key TEXT UNIQUE NOT NULL)")
	if err != nil {
		db.Close()
		return nil, err
	}
	if _, err = db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	if err = migrateGitAccounts(db); err != nil {
		db.Close()
		return nil, err
	}
	if err = initializeTasks(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// SQLite CHECK constraints require rebuilding the table. Preserve the child
// rows before dropping the old table since foreign keys cascade on delete.
func migrateGitAccounts(db *sql.DB) error {
	var ddl string
	if err := db.QueryRow("SELECT sql FROM sqlite_master WHERE type='table' AND name='git_credentials'").Scan(&ddl); err != nil {
		return err
	}
	if strings.Contains(ddl, "'gitlab'") {
		return nil
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`
 CREATE TEMP TABLE old_accounts AS SELECT * FROM git_credentials;
 CREATE TEMP TABLE old_policy AS SELECT * FROM forge_policy;
 DROP TABLE forge_policy;
 DROP TABLE git_credentials;
 ` + gitAccountSchema + `
 INSERT INTO git_credentials SELECT provider,origin,encrypted,automatic,updated FROM old_accounts;
 INSERT INTO forge_policy SELECT provider,pulls,comments,reruns FROM old_policy;
 DROP TABLE old_policy;
 DROP TABLE old_accounts;`)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func respond(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	respond(w, code, map[string]string{"error": msg})
}
func dbError(w http.ResponseWriter) { fail(w, 500, "Could not access the workspace database.") }

func Handler(db *sql.DB, assets fs.FS, addr string, cfg Config) (http.Handler, error) {
	if cfg.codexReady == nil {
		cfg.codexReady = deepseek.CodexAvailable
	}
	if cfg.ownerProjectReady == nil {
		cfg.ownerProjectReady = deepseek.OwnerProjectReady
	}
	if cfg.isolationReady == nil {
		cfg.isolationReady = deepseek.IsolationAvailable
	}
	if cfg.Data != "" {
		data, err := filepath.Abs(cfg.Data)
		if err != nil {
			return nil, err
		}
		cfg.Data = data
	}
	if cfg.Root != "" {
		p, err := filepath.Abs(cfg.Root)
		if err != nil {
			return nil, err
		}
		p, err = filepath.EvalSymlinks(p)
		if err != nil {
			return nil, err
		}
		cfg.Root = p
	}
	cfg.Git.Root = cfg.Root
	if err := cfg.Git.Check(); err != nil {
		return nil, err
	}
	auth := &access{db: db, setupFile: setupPath(cfg.Data)}
	if err := auth.prepare(); err != nil {
		return nil, err
	}
	accounts := &gitAccounts{db: db, cfg: cfg}
	if err := accounts.loadGitea(); err != nil {
		return nil, err
	}
	jobs := &chats{db: db, cfg: cfg, accounts: accounts, auth: auth}
	auth.jobs = jobs
	mux := http.NewServeMux()
	auth.routes(mux)
	accounts.routes(mux, auth)
	jobs.routes(mux)
	jobs.cloneRoutes(mux)
	gateway := jobs.editorGateway(addr)
	mux.HandleFunc("POST /api/v1/workspaces/{id}/editor", gateway.issue)
	mux.HandleFunc("PUT /api/v1/workspaces/{id}/editor/trust", gateway.trust)
	mux.HandleFunc("GET /api/v1/resources", jobs.resources)
	mux.HandleFunc("GET /api/v1/tasks", jobs.tasks)
	mux.HandleFunc("POST /api/v1/tasks/{id}/stop", jobs.stopTask)
	mux.HandleFunc("POST /api/v1/tasks/stop", jobs.stopTasks)
	mux.HandleFunc("POST /api/v1/workspaces/{id}/git", jobs.git)
	mux.HandleFunc("GET /api/v1/workspaces/{id}/openspec", jobs.openSpec)
	mux.HandleFunc("POST /api/v1/workspaces/{id}/openspec", jobs.openSpec)
	mux.HandleFunc("GET /api/v1/workspaces/{id}/openspec/stages/{task}", jobs.stageStatus)
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		if db.PingContext(r.Context()) != nil {
			dbError(w)
			return
		}
		respond(w, 200, map[string]any{"editor": jobs.editorAvailable(), "status": "ok", "platform": runtime.GOOS, "arch": runtime.GOARCH, "version": Version, "build": Build})
	})
	mux.HandleFunc("GET /api/v1/agents", func(w http.ResponseWriter, r *http.Request) {
		if actor(r).Developer {
			respond(w, 200, []agent{{ID: "codex", Name: "OpenAI Codex", Available: cfg.codexReady()}, {ID: "deepseek", Name: "DeepSeek", Available: cfg.isolationReady()}})
			return
		}
		agents := []agent{{ID: "codex", Name: "OpenAI Codex"}, {ID: "claude", Name: "Claude Code"}}
		for i, a := range agents {
			_, err := exec.LookPath(a.ID)
			agents[i].Available = err == nil || (a.ID == "codex" && cfg.Socket != "")
		}
		if cfg.DeepSocket != "" {
			info, err := os.Stat(cfg.DeepSocket)
			agents = append(agents, agent{ID: "deepseek", Name: "DeepSeek", Available: err == nil && info.Mode()&os.ModeSocket != 0})
		}
		respond(w, 200, agents)
	})
	mux.HandleFunc("GET /api/v1/workspaces", func(w http.ResponseWriter, r *http.Request) {
		u := actor(r)
		rows, err := db.QueryContext(r.Context(), `SELECT w.id,w.path,w.agent,coalesce(t.trusted,1)
 FROM workspaces w LEFT JOIN developer_workspaces d ON d.workspace=w.id
 LEFT JOIN editor_trust t ON t.workspace=w.id AND t.uid=?
 WHERE coalesce(d.uid,0)=? ORDER BY w.id DESC`, u.ID, u.privateID())
		if err != nil {
			dbError(w)
			return
		}
		defer rows.Close()
		list := []workspace{}
		for rows.Next() {
			var item workspace
			if rows.Scan(&item.ID, &item.Path, &item.Agent, &item.EditorTrusted) != nil {
				dbError(w)
				return
			}
			if u.Developer {
				item.Path = filepath.Base(filepath.Dir(item.Path))
			}
			list = append(list, item)
		}
		if rows.Err() != nil {
			dbError(w)
			return
		}
		respond(w, 200, list)
	})
	mux.HandleFunc("POST /api/v1/workspaces", func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Path, Agent string }
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
		dec.DisallowUnknownFields()
		if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF {
			fail(w, 400, "Provide a directory and a supported agent.")
			return
		}
		if actor(r).Developer {
			jobs.createPrivateWorkspace(w, r, input.Path, input.Agent)
			return
		}
		if input.Agent != "claude" && input.Agent != "codex" {
			fail(w, 400, "Unknown workspace agent.")
			return
		}
		if !filepath.IsAbs(input.Path) || (runtime.GOOS == "windows" && strings.HasPrefix(filepath.ToSlash(input.Path), "//")) {
			fail(w, 400, "Enter an absolute local path on the server.")
			return
		}
		path, err := filepath.EvalSymlinks(input.Path)
		if err != nil {
			fail(w, 400, "Directory not found on the server.")
			return
		}
		info, err := os.Stat(path)
		if err != nil || !info.IsDir() {
			fail(w, 400, "Select an existing directory.")
			return
		}
		if cfg.Root != "" && !jobs.valid(path) {
			fail(w, 400, "Choose a folder under the configured workspace root.")
			return
		}
		jobs.mu.Lock()
		defer jobs.mu.Unlock()
		if jobs.clone.State == "running" {
			fail(w, 409, "Wait for the clone to finish.")
			return
		}
		key := pathKey(path)
		var id int64
		err = db.QueryRowContext(r.Context(), "INSERT INTO workspaces(path,agent,path_key) VALUES(?,?,?) ON CONFLICT(path_key) DO NOTHING RETURNING id", path, input.Agent, key).Scan(&id)
		if err == sql.ErrNoRows {
			fail(w, 409, "This workspace is already registered.")
			return
		}
		if err != nil {
			dbError(w)
			return
		}
		if cfg.Root != "" && jobs.run == nil && !jobs.gitBusy && len(jobs.queue) == 0 {
			if info, err := os.Lstat(filepath.Join(path, ".git")); err == nil && info.IsDir() {
				git := jobs.accounts.gitConfig()
				current := git.Run(repository.Operation{Action: "status", Directory: path})
				if current.Error == "" && current.Head != "" {
					git.Run(repository.Operation{Action: "openspec-identity", Directory: path, Branch: current.Branch, Head: current.Head, Confirm: true})
				}
			}
		}
		respond(w, 201, workspace{id, path, input.Agent, true})
	})
	mux.HandleFunc("DELETE /api/v1/workspaces/{id}", func(w http.ResponseWriter, r *http.Request) {
		jobs.mu.Lock()
		defer jobs.mu.Unlock()
		if jobs.gitBusy || jobs.run != nil || len(jobs.queue) > 0 || jobs.clone.State == "running" {
			fail(w, 409, "Wait for the running task before removing workspaces.")
			return
		}
		result, err := db.ExecContext(r.Context(), "DELETE FROM workspaces WHERE id=? AND NOT EXISTS(SELECT 1 FROM developer_workspaces WHERE workspace=workspaces.id)", r.PathValue("id"))
		if err != nil {
			dbError(w)
			return
		}
		if n, _ := result.RowsAffected(); n == 0 {
			fail(w, 404, "Workspace not found.")
			return
		}
		w.WriteHeader(204)
	})
	mux.HandleFunc("GET /api/", http.NotFound)
	mux.Handle("GET /", http.FileServerFS(assets))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host == gateway.host && gateway.host != addr {
			gateway.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; object-src 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		origin := r.Header.Get("Origin")
		if r.Host != addr || (origin != "" && origin != "http://"+addr) || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			fail(w, 403, "Local requests only.")
			return
		}
		if auth.allowed(w, r) {
			mux.ServeHTTP(w, r)
		}
	}), nil
}
