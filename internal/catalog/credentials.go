package catalog

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
)

// Only the web service reads the key. Git workers receive one operation at a time.
type gitAccounts struct {
	db               *sql.DB
	cfg              Config
	keyMu            sync.Mutex
	rejectedDeepSeek sync.Map
	originMu         sync.RWMutex
	override         string
}
type gitSecret struct{ Username, Token string }
type gitAccount struct {
	Policy        forgePolicy `json:"policy"`
	Provider      string      `json:"provider"`
	Origin        string      `json:"origin"`
	Username      string      `json:"username"`
	Saved         bool        `json:"saved"`
	Automatic     bool        `json:"automatic"`
	Unavailable   bool        `json:"unavailable"`
	Updated       int64       `json:"updated"`
	DefaultOrigin string      `json:"defaultOrigin,omitempty"`
	RelayOrigin   string      `json:"relayOrigin,omitempty"`
}

const keyError = "Cannot open saved Git credentials. Check the server key or replace the credential in Settings."

func (g *gitAccounts) key(create bool) (cipher.AEAD, error) {
	g.keyMu.Lock()
	defer g.keyMu.Unlock()
	path := g.cfg.GitKey
	if path == "" {
		path = filepath.Join(g.cfg.Data, "git-credentials.key")
	}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) && create && g.cfg.GitKey == "" {
		var existing bool
		if err = g.db.QueryRow("SELECT EXISTS(SELECT 1 FROM git_credentials UNION ALL SELECT 1 FROM deepseek_key UNION ALL SELECT 1 FROM developer_keys UNION ALL SELECT 1 FROM openai_key)").Scan(&existing); err != nil || existing {
			return nil, errors.New(keyError)
		}
		key := make([]byte, 32)
		if _, err = rand.Read(key); err != nil {
			return nil, err
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return nil, err
		}
		_, err = f.Write(key)
		if e := f.Close(); err == nil {
			err = e
		}
		if err != nil {
			return nil, err
		}
		info, err = os.Lstat(path)
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() != 32 || (runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
		return nil, errors.New(keyError)
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) != 32 {
		return nil, errors.New(keyError)
	}
	block, err := aes.NewCipher(b)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func (g *gitAccounts) provider(id string) gitAccount {
	a := gitAccount{Provider: id}
	switch id {
	case "gitlab":
		a.Origin = repository.GitLab
	case "github":
		a.Origin = repository.GitHub
	case "gitea":
		a.Origin = g.gitConfig().Gitea
		a.DefaultOrigin = g.cfg.Git.Gitea
		if g.cfg.Git.Relay != "" {
			a.RelayOrigin = a.DefaultOrigin
		}
	}
	return a
}
func (a gitAccount) binding() []byte {
	return []byte("agentgate/git/v1\x00" + a.Provider + "\x00" + a.Origin)
}

func (g *gitAccounts) read(a gitAccount) (gitAccount, gitSecret, error) {
	var secret gitSecret
	var encrypted []byte
	var origin string
	err := g.db.QueryRow("SELECT origin,encrypted,automatic,updated,coalesce(pulls,0),coalesce(comments,0),coalesce(reruns,0) FROM git_credentials LEFT JOIN forge_policy USING(provider) WHERE provider=?", a.Provider).Scan(&origin, &encrypted, &a.Automatic, &a.Updated, &a.Policy.Pulls, &a.Policy.Comments, &a.Policy.Reruns)
	if errors.Is(err, sql.ErrNoRows) {
		return a, secret, nil
	}
	if err != nil {
		return a, secret, err
	}
	a.Saved = true
	if a.Origin == origin && origin != "" {
		if k, e := g.key(false); e == nil {
			if data, e := k.Open(nil, nil, encrypted, a.binding()); e == nil && json.Unmarshal(data, &secret) == nil && secret.Token != "" {
				a.Username = secret.Username
				return a, secret, nil
			}
		}
	}
	a.Unavailable = true
	return a, gitSecret{}, nil
}

func (g *gitAccounts) save(a gitAccount, secret gitSecret, automatic bool) error {
	k, err := g.key(true)
	if err != nil {
		return err
	}
	plain, err := json.Marshal(secret)
	if err != nil {
		return err
	}
	encrypted := k.Seal(nil, nil, plain, a.binding())
	_, err = g.db.Exec(`INSERT INTO git_credentials(provider,origin,encrypted,automatic,updated) VALUES(?,?,?,?,unixepoch())
 ON CONFLICT(provider) DO UPDATE SET origin=excluded.origin, encrypted=excluded.encrypted, automatic=excluded.automatic,updated=excluded.updated`, a.Provider, a.Origin, encrypted, automatic)
	return err
}

// Normalize first. Never choose a key by browser-provided provider or hostname alone.
func (g *gitAccounts) apply(cfg repository.Config, r *repository.Request) error {
	if err := cfg.Normalize(r); err != nil {
		return err
	}
	if r.Token != "" {
		return nil
	}
	target := accountFor(cfg, r.Source)
	a, secret, err := g.read(target)
	if err != nil || a.Automatic && a.Unavailable {
		return errors.New(keyError)
	}
	if a.Saved && a.Automatic {
		r.Username, r.Token = secret.Username, secret.Token
	}
	return nil
}

func accountFor(cfg repository.Config, source string) gitAccount {
	origin := cfg.Origin(source)
	id := "gitea"
	switch origin {
	case repository.GitHub:
		id = "github"
	case repository.GitLab:
		id = "gitlab"
	}
	return gitAccount{Provider: id, Origin: origin}
}

func (g *gitAccounts) routes(m *http.ServeMux, auth *access) {
	g.deepseekRoutes(m, auth)
	m.HandleFunc("PUT /api/v1/settings/gitea", g.setGitea)
	m.HandleFunc("POST /api/v1/settings/git/{provider}/check", g.checkConnection)
	m.HandleFunc("GET /api/v1/settings/git", func(w http.ResponseWriter, r *http.Request) {
		list := []gitAccount{}
		for _, id := range []string{"github", "gitlab", "gitea"} {
			a, _, err := g.read(g.provider(id))
			if err != nil {
				dbError(w)
				return
			}
			list = append(list, a)
		}
		respond(w, 200, list)
	})
	m.HandleFunc("PUT /api/v1/settings/git/{provider}", func(w http.ResponseWriter, r *http.Request) {
		a := g.provider(r.PathValue("provider"))
		var in struct {
			Origin, Username, Token string
			Automatic               *bool
		}
		if !decode(w, r, &in) {
			return
		}
		if a.Origin == "" || a.Origin != in.Origin {
			fail(w, 400, "Check the configured Git provider and reload Settings.")
			return
		}
		user := strings.TrimSpace(in.Username)
		if strings.TrimSpace(in.Token) == "" || strings.ContainsAny(in.Token, "\t\r\n ") || strings.ContainsAny(user, "\t\r\n ") {
			fail(w, 400, "Enter a valid Git username and access token.")
			return
		}
		if err := repository.ValidateCredentials(a.Origin, user, in.Token); err != nil {
			fail(w, 400, err.Error())
			return
		}
		if err := g.save(a, gitSecret{user, in.Token}, in.Automatic == nil || *in.Automatic); err != nil {
			fail(w, 500, keyError)
			return
		}
		w.WriteHeader(204)
	})
	m.HandleFunc("PATCH /api/v1/settings/git/{provider}", func(w http.ResponseWriter, r *http.Request) {
		a := g.provider(r.PathValue("provider"))
		var in struct {
			Automatic *bool
			Policy    *forgePolicy
			Origin    string
		}
		if !decode(w, r, &in) {
			return
		}
		if a.Origin == "" || in.Origin != a.Origin || in.Automatic == nil {
			fail(w, 400, "Check the provider and automatic use setting.")
			return
		}
		tx, err := g.db.Begin()
		if err != nil {
			dbError(w)
			return
		}
		defer tx.Rollback()
		result, err := tx.Exec("UPDATE git_credentials SET automatic=? WHERE provider=? AND origin=?", *in.Automatic, a.Provider, a.Origin)
		if err != nil {
			dbError(w)
			return
		}
		if n, _ := result.RowsAffected(); n == 0 {
			fail(w, 404, "Credential not found.")
			return
		}
		if p := in.Policy; p != nil {
			if _, err = tx.Exec("INSERT OR REPLACE INTO forge_policy(provider,pulls,comments,reruns) VALUES(?,?,?,?)", a.Provider, p.Pulls, p.Comments, p.Reruns); err != nil {
				dbError(w)
				return
			}
		}
		if tx.Commit() != nil {
			dbError(w)
			return
		}
		w.WriteHeader(204)
	})
	m.HandleFunc("DELETE /api/v1/settings/git/{provider}", func(w http.ResponseWriter, r *http.Request) {
		result, err := g.db.Exec("DELETE FROM git_credentials WHERE provider=?", r.PathValue("provider"))
		if err != nil {
			dbError(w)
			return
		}
		if n, _ := result.RowsAffected(); n == 0 {
			fail(w, 404, "Credential not found.")
			return
		}
		w.WriteHeader(204)
	})
	m.HandleFunc("POST /api/v1/settings/git/{provider}/copy", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Password, Origin string }
		if !decode(w, r, &in) || !auth.recheckOwner(w, r, in.Password) {
			return
		}
		a, secret, err := g.read(g.provider(r.PathValue("provider")))
		if err != nil || a.Unavailable {
			fail(w, 409, keyError)
			return
		}
		if !a.Saved || a.Origin != in.Origin {
			fail(w, 404, "Credential not found.")
			return
		}
		respond(w, 200, map[string]string{"token": secret.Token})
	})
}

func (g *gitAccounts) checkConnection(w http.ResponseWriter, r *http.Request) {
	var in struct{ Origin, Repository string }
	if !decode(w, r, &in) {
		return
	}
	cfg := g.gitConfig()
	a := g.provider(r.PathValue("provider"))
	if a.Provider == "gitea" {
		a.Origin = cfg.Gitea
	}
	if a.Origin == "" || in.Origin != a.Origin {
		fail(w, 400, "Check the configured Git provider and reload Settings.")
		return
	}
	p := repository.Probe{Origin: a.Origin, Repository: strings.TrimSpace(in.Repository)}
	p.Repository = strings.TrimPrefix(p.Repository, p.Origin+"/")
	if in.Repository != "" && (p.Repository == "" || !p.ValidRepository()) {
		fail(w, 400, "Enter owner/repository or a repository URL on the displayed server.")
		return
	}
	a, secret, err := g.read(a)
	if err != nil || a.Unavailable {
		fail(w, 409, keyError)
		return
	}
	if !a.Saved {
		fail(w, 404, "Credential not found.")
		return
	}
	p.Username, p.Token = secret.Username, secret.Token
	respond(w, 200, cfg.CheckAccess(r.Context(), p))
}

func (a *access) recheckOwner(w http.ResponseWriter, r *http.Request, password string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	for len(a.copyAttempts) > 0 && now.Sub(a.copyAttempts[0]) > time.Minute {
		a.copyAttempts = a.copyAttempts[1:]
	}
	if len(a.copyAttempts) >= 5 {
		fail(w, 429, "Too many copy attempts. Try again in a minute.")
		return false
	}
	u, err := a.current(r)
	var salt string
	var hash []byte
	if err != nil || !u.Owner || a.db.QueryRow("SELECT salt,hash FROM users WHERE id=?", u.ID).Scan(&salt, &hash) != nil || subtle.ConstantTimeCompare(hash, passwordHash(password, salt)) != 1 {
		a.copyAttempts = append(a.copyAttempts, now)
		fail(w, 403, "Incorrect AgentGate owner password.")
		return false
	}
	a.copyAttempts = nil
	return true
}
