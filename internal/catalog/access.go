package catalog

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const gitAccountSchema = `CREATE TABLE IF NOT EXISTS git_credentials(
 provider TEXT PRIMARY KEY CHECK(provider IN ('github','gitlab','gitea')),
 origin TEXT NOT NULL, encrypted BLOB NOT NULL, automatic INTEGER NOT NULL, updated INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS forge_policy(
 provider TEXT PRIMARY KEY REFERENCES git_credentials(provider) ON DELETE CASCADE,
 pulls INTEGER NOT NULL, comments INTEGER NOT NULL, reruns INTEGER NOT NULL
);
CREATE TRIGGER IF NOT EXISTS reset_forge_policy AFTER UPDATE OF encrypted ON git_credentials
 BEGIN DELETE FROM forge_policy WHERE provider=NEW.provider; END;
`

const schema = `
PRAGMA foreign_keys=ON;
CREATE TABLE IF NOT EXISTS users(
 id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT UNIQUE NOT NULL COLLATE NOCASE,
 salt TEXT NOT NULL, hash BLOB NOT NULL, owner INTEGER NOT NULL DEFAULT 0,
 disabled INTEGER NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX IF NOT EXISTS sole_owner ON users(owner) WHERE owner=1;
CREATE TABLE IF NOT EXISTS sessions(
 digest BLOB PRIMARY KEY, uid INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 expires INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS gitea_settings(
 id INTEGER PRIMARY KEY CHECK(id=1), origin TEXT NOT NULL
);
` + gitAccountSchema + `CREATE TABLE IF NOT EXISTS deepseek_key(
 id INTEGER PRIMARY KEY CHECK(id=1), encrypted BLOB NOT NULL, updated INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS chats(
 id INTEGER PRIMARY KEY AUTOINCREMENT, workspace INTEGER NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
 remote TEXT NOT NULL DEFAULT '', title TEXT NOT NULL, status TEXT NOT NULL,
 model TEXT NOT NULL, effort TEXT NOT NULL, updated INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS deepseek_chats(
 chat INTEGER PRIMARY KEY REFERENCES chats(id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS events(
 id INTEGER PRIMARY KEY AUTOINCREMENT, chat INTEGER NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
 kind TEXT NOT NULL, body TEXT NOT NULL, created INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS chat_log ON events(chat,id);
INSERT INTO events(chat,kind,body,created)
 SELECT id,'error','Server restarted. Check the working tree before continuing.',unixepoch()
 FROM chats WHERE status='running';
UPDATE chats SET status='interrupted' WHERE status='running';
`

type account struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Owner    bool   `json:"owner"`
	Disabled bool   `json:"disabled"`
}
type access struct {
	db           *sql.DB
	setupFile    string
	mu           sync.Mutex
	attempts     []time.Time
	copyAttempts []time.Time
}

func token() string { b := make([]byte, 32); _, _ = rand.Read(b); return hex.EncodeToString(b) }
func passwordHash(password, salt string) []byte {
	key, err := pbkdf2.Key(sha256.New, password, []byte(salt), 600000, 32)
	if err != nil {
		panic(err)
	}
	return key
}

func (a *access) prepare() error {
	var n int
	if err := a.db.QueryRow("SELECT count(*) FROM users WHERE owner=1").Scan(&n); err != nil {
		return err
	}
	if n != 0 {
		return nil
	}
	f, err := os.OpenFile(a.setupFile, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = f.WriteString(token() + "\n")
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}
func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10))
	d.DisallowUnknownFields()
	if d.Decode(target) != nil || d.Decode(new(any)) != io.EOF {
		fail(w, 400, "Invalid request.")
		return false
	}
	return true
}

var username = regexp.MustCompile("^[a-zA-Z0-9._-]{1,48}$")

func validPassword(s string) bool { return len(s) >= 12 && len(s) <= 512 && strings.TrimSpace(s) != "" }

const cookieName = "agentgate_session"

func sessionID(r *http.Request) []byte {
	c, e := r.Cookie(cookieName)
	if e != nil {
		return nil
	}
	sum := sha256.Sum256([]byte(c.Value))
	return sum[:]
}
func setCookie(w http.ResponseWriter, v string, ttl int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: v, MaxAge: ttl, Path: "/api/v1", HttpOnly: true, SameSite: http.SameSiteStrictMode})
}
func (a *access) current(r *http.Request) (account, error) {
	var u account
	err := a.db.QueryRow("SELECT u.id,u.name,u.owner FROM users u JOIN sessions s ON s.uid=u.id WHERE s.digest=? AND s.expires>unixepoch() AND u.disabled=0", sessionID(r)).Scan(&u.ID, &u.Name, &u.Owner)
	return u, err
}

func (a *access) authenticate(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Password, Code string }
	if !decode(w, r, &in) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	for len(a.attempts) > 0 && now.Sub(a.attempts[0]) > time.Minute {
		a.attempts = a.attempts[1:]
	}
	if len(a.attempts) >= 10 {
		fail(w, 429, "Too many sign-in attempts. Try again in a minute.")
		return
	}
	a.attempts = append(a.attempts, now)
	if r.URL.Path == "/api/v1/auth/setup" {
		code, err := os.ReadFile(a.setupFile)
		if err != nil || len(in.Code) != 64 || subtle.ConstantTimeCompare([]byte(strings.TrimSpace(string(code))), []byte(in.Code)) != 1 {
			fail(w, 403, "Invalid or expired setup code.")
			return
		}
		if !username.MatchString(in.Name) || !validPassword(in.Password) {
			fail(w, 400, "Choose a username and a password of at least 12 characters.")
			return
		}
		salt := token()
		if _, err = a.db.Exec("INSERT INTO users(name,salt,hash,owner) VALUES(?,?,?,1)", in.Name, salt, passwordHash(in.Password, salt)); err != nil {
			fail(w, 409, "Owner setup unavailable.")
			return
		}
		_ = os.Remove(a.setupFile)
	}
	var u account
	var salt string
	var hash []byte
	err := a.db.QueryRow("SELECT id,name,owner,salt,hash FROM users WHERE name=? AND disabled=0", in.Name).Scan(&u.ID, &u.Name, &u.Owner, &salt, &hash)
	if subtle.ConstantTimeCompare(hash, passwordHash(in.Password, salt)) != 1 || err != nil {
		fail(w, 401, "Invalid username or password.")
		return
	}
	raw := token()
	sum := sha256.Sum256([]byte(raw))
	const ttl = 7 * 24 * 3600
	_, _ = a.db.Exec("DELETE FROM sessions WHERE expires<=unixepoch() OR digest=?", sessionID(r))
	if _, err = a.db.Exec("INSERT INTO sessions VALUES(?,?,?)", sum[:], u.ID, now.Unix()+ttl); err != nil {
		dbError(w)
		return
	}
	a.attempts = nil
	setCookie(w, raw, ttl)
	respond(w, 200, u)
}
func (a *access) routes(m *http.ServeMux) {
	m.HandleFunc("POST /api/v1/auth/setup", a.authenticate)
	m.HandleFunc("POST /api/v1/auth/login", a.authenticate)
	m.HandleFunc("GET /api/v1/auth/me", func(w http.ResponseWriter, r *http.Request) {
		u, e := a.current(r)
		if e == nil {
			respond(w, 200, map[string]any{"user": u})
			return
		}
		var exists bool
		if a.db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE owner=1)").Scan(&exists) != nil {
			dbError(w)
			return
		}
		respond(w, 200, map[string]bool{"setup": !exists})
	})
	m.HandleFunc("POST /api/v1/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		if _, err := a.db.Exec("DELETE FROM sessions WHERE digest=?", sessionID(r)); err != nil {
			dbError(w)
			return
		}
		setCookie(w, "", -1)
		w.WriteHeader(204)
	})
	m.HandleFunc("POST /api/v1/auth/password", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Current, Password string }
		if !decode(w, r, &in) {
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		u, err := a.current(r)
		var salt string
		var hash []byte
		if err != nil || a.db.QueryRow("SELECT salt,hash FROM users WHERE id=?", u.ID).Scan(&salt, &hash) != nil || subtle.ConstantTimeCompare(hash, passwordHash(in.Current, salt)) != 1 {
			fail(w, 403, "Incorrect password.")
			return
		}
		if !validPassword(in.Password) {
			fail(w, 400, "Use at least 12 characters.")
			return
		}
		if a.update(u.ID, in.Password, nil) != nil {
			dbError(w)
			return
		}
		setCookie(w, "", -1)
		w.WriteHeader(204)
	})
	m.HandleFunc("GET /api/v1/users", func(w http.ResponseWriter, r *http.Request) {
		rows, e := a.db.Query("SELECT id,name,owner,disabled FROM users ORDER BY id")
		if e != nil {
			dbError(w)
			return
		}
		defer rows.Close()
		list := []account{}
		for rows.Next() {
			var u account
			if rows.Scan(&u.ID, &u.Name, &u.Owner, &u.Disabled) != nil {
				dbError(w)
				return
			}
			list = append(list, u)
		}
		if rows.Err() != nil {
			dbError(w)
			return
		}
		respond(w, 200, list)
	})
	m.HandleFunc("POST /api/v1/users", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Name, Password string }
		if !decode(w, r, &in) {
			return
		}
		if !username.MatchString(in.Name) || !validPassword(in.Password) {
			fail(w, 400, "Invalid username or password.")
			return
		}
		salt := token()
		result, e := a.db.Exec("INSERT INTO users(name,salt,hash) VALUES(?,?,?)", in.Name, salt, passwordHash(in.Password, salt))
		if e != nil {
			fail(w, 409, "Username unavailable.")
			return
		}
		id, _ := result.LastInsertId()
		respond(w, 201, account{ID: id, Name: in.Name})
	})
	m.HandleFunc("PATCH /api/v1/users/{id}", a.manage)
	m.HandleFunc("DELETE /api/v1/users/{id}", a.manage)
}
func (a *access) manage(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var id int64
	if a.db.QueryRow("SELECT id FROM users WHERE id=? AND owner=0", r.PathValue("id")).Scan(&id) != nil {
		fail(w, 404, "Viewer not found.")
		return
	}
	if r.Method == "DELETE" {
		if _, e := a.db.Exec("DELETE FROM users WHERE id=?", id); e != nil {
			dbError(w)
			return
		}
	} else {
		var in struct {
			Password string
			Disabled *bool
		}
		if !decode(w, r, &in) {
			return
		}
		if (in.Password == "" && in.Disabled == nil) || (in.Password != "" && !validPassword(in.Password)) {
			fail(w, 400, "Invalid password or status.")
			return
		}
		if a.update(id, in.Password, in.Disabled) != nil {
			dbError(w)
			return
		}
	}
	w.WriteHeader(204)
}
func (a *access) update(id int64, password string, disabled *bool) error {
	tx, e := a.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if disabled != nil {
		if _, e = tx.Exec("UPDATE users SET disabled=? WHERE id=?", *disabled, id); e != nil {
			return e
		}
	}
	if password != "" {
		salt := token()
		if _, e = tx.Exec("UPDATE users SET salt=?,hash=? WHERE id=?", salt, passwordHash(password, salt), id); e != nil {
			return e
		}
	}
	if _, e = tx.Exec("DELETE FROM sessions WHERE uid=?", id); e != nil {
		return e
	}
	return tx.Commit()
}

func (a *access) allowed(w http.ResponseWriter, r *http.Request) bool {
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		return true
	}
	if r.Method != "GET" && r.Method != "HEAD" && r.Header.Get("X-AgentGate") != "1" {
		fail(w, 403, "Missing request header.")
		return false
	}
	switch r.URL.Path {
	case "/api/v1/health", "/api/v1/auth/me", "/api/v1/auth/login", "/api/v1/auth/setup":
		return true
	}
	u, err := a.current(r)
	if err != nil {
		fail(w, 401, "Sign in to continue.")
		return false
	}
	if u.Owner || r.URL.Path == "/api/v1/auth/logout" || r.URL.Path == "/api/v1/auth/password" ||
		(r.Method == "GET" && (r.URL.Path == "/api/v1/agents" || r.URL.Path == "/api/v1/workspaces")) {
		return true
	}
	fail(w, 403, "Only the server owner can do this.")
	return false
}

func setupPath(data string) string { return filepath.Join(data, "setup-code") }
