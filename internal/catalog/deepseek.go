package catalog

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const deepBinding = "agentgate/deepseek/v1/https://api.deepseek.com"
const deepKeyError = "Check the DeepSeek API key in Settings and the server encryption key."

func (g *gitAccounts) deepKey() (string, int64, error) { return g.keyFor(0) }
func deepScope(id int64) []byte {
	if id == 0 {
		return []byte(deepBinding)
	}
	return []byte(deepBinding + "/developer/" + strconv.FormatInt(id, 10))
}
func (g *gitAccounts) keyFor(id int64) (string, int64, error) {
	var encrypted []byte
	var updated int64
	query := "SELECT encrypted, updated FROM deepseek_key WHERE id=1"
	if id != 0 {
		query = "SELECT encrypted,updated FROM developer_keys WHERE uid=?"
	}
	var err error
	if id == 0 {
		err = g.db.QueryRow(query).Scan(&encrypted, &updated)
	} else {
		err = g.db.QueryRow(query, id).Scan(&encrypted, &updated)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, nil
	}
	if err != nil {
		return "", 0, err
	}
	k, err := g.key(false)
	if err != nil {
		return "", updated, err
	}
	data, err := k.Open(nil, nil, encrypted, deepScope(id))
	return string(data), updated, err
}

func (g *gitAccounts) deepRejected(id int64, key string) bool {
	rejected, _ := g.rejectedDeepSeek.Load(id)
	return rejected == sha256.Sum256([]byte(key))
}

func (g *gitAccounts) deepseekRoutes(m *http.ServeMux, auth *access) {
	m.HandleFunc("POST /api/v1/settings/deepseek/check", g.probeDeepSeek)
	m.HandleFunc("GET /api/v1/settings/deepseek", func(w http.ResponseWriter, r *http.Request) {
		id := actor(r).privateID()
		token, updated, err := g.keyFor(id)
		info, e := os.Stat(g.cfg.DeepSocket)
		enabled := e == nil && info.Mode()&os.ModeSocket != 0
		if id != 0 {
			enabled = g.cfg.isolationReady()
		}
		respond(w, 200, map[string]any{"saved": token != "" || updated > 0, "updated": updated, "unavailable": err != nil, "enabled": enabled, "invalid": g.deepRejected(id, token)})
	})
	m.HandleFunc("PUT /api/v1/settings/deepseek", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Token string }
		if !decode(w, r, &in) {
			return
		}
		if len(in.Token) < 1 || len(in.Token) > 1024 || strings.IndexFunc(in.Token, func(c rune) bool { return c < 33 || c > 126 }) >= 0 {
			fail(w, 400, "Enter a valid DeepSeek API key.")
			return
		}
		k, err := g.key(true)
		if err != nil {
			fail(w, 500, deepKeyError)
			return
		}
		id := actor(r).privateID()
		encrypted := k.Seal(nil, nil, []byte(in.Token), deepScope(id))
		if id == 0 {
			_, err = g.db.Exec("INSERT OR REPLACE INTO deepseek_key VALUES(1,?,unixepoch())", encrypted)
		} else {
			_, err = g.db.Exec("INSERT OR REPLACE INTO developer_keys VALUES(?,?,unixepoch())", id, encrypted)
		}
		if err != nil {
			dbError(w)
			return
		}
		w.WriteHeader(204)
	})
	m.HandleFunc("DELETE /api/v1/settings/deepseek", func(w http.ResponseWriter, r *http.Request) {
		var err error
		if id := actor(r).privateID(); id != 0 {
			_, err = g.db.Exec("DELETE FROM developer_keys WHERE uid=?", id)
		} else {
			_, err = g.db.Exec("DELETE FROM deepseek_key")
		}
		if err != nil {
			dbError(w)
			return
		}
		w.WriteHeader(204)
	})
	m.HandleFunc("POST /api/v1/settings/deepseek/copy", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Password string }
		if !decode(w, r, &in) || !auth.recheckOwner(w, r, in.Password) {
			return
		}
		token, _, err := g.deepKey()
		if err != nil || token == "" {
			fail(w, 409, deepKeyError)
			return
		}
		respond(w, 200, map[string]string{"token": token})
	})
}

func (g *gitAccounts) probeDeepSeek(w http.ResponseWriter, r *http.Request) {
	var in struct{ Token string }
	if !decode(w, r, &in) {
		return
	}
	key := in.Token
	if key == "" {
		var err error
		key, _, err = g.keyFor(actor(r).privateID())
		if err != nil || key == "" {
			fail(w, 409, deepKeyError)
			return
		}
	}
	if len(key) > 1024 || strings.IndexFunc(key, func(c rune) bool { return c < 33 || c > 126 }) >= 0 {
		fail(w, 400, "Enter a valid DeepSeek API key.")
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, "https://api.deepseek.com/user/balance", nil)
	if err != nil {
		fail(w, 502, "Cannot reach DeepSeek.")
		return
	}
	req.Header.Set("Authorization", "Bearer "+key)
	client := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		fail(w, 502, "Cannot reach DeepSeek.")
		return
	}
	defer res.Body.Close()
	if res.StatusCode == 401 || res.StatusCode == 403 {
		if in.Token == "" {
			g.rejectedDeepSeek.Store(actor(r).privateID(), sha256.Sum256([]byte(key)))
		}
		respond(w, 200, map[string]bool{"valid": false, "available": false})
		return
	}
	var status struct {
		Available *bool `json:"is_available"`
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&status) != nil || status.Available == nil {
		fail(w, 502, "DeepSeek could not verify this key.")
		return
	}
	if in.Token == "" {
		g.rejectedDeepSeek.Delete(actor(r).privateID())
	}
	respond(w, 200, map[string]bool{"valid": true, "available": *status.Available})
}
