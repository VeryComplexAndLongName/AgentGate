package catalog

import (
	"context"
	"crypto/subtle"
	"net"
	"net/http"
	"net/http/httputil"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/editor"
)

type editorGateway struct {
	jobs          *chats
	primary, host string
	mu            sync.Mutex
	launching     sync.Mutex
	grants        map[string]editorGrant
	sessions      map[string]*editorSession
}
type editorGrant struct {
	user      account
	login     []byte
	workspace int64
	folder    string
}
type editorSession struct {
	editorGrant
	id, secret string
	worker     *editor.Worker
	ctx        context.Context
	cancel     context.CancelFunc
	proxy      http.Handler
}

func (s *chats) editorAvailable() bool {
	if s.cfg.editorReady != nil {
		return s.cfg.editorReady()
	}
	return editor.Available()
}

func (s *chats) editorGateway(addr string) *editorGateway {
	_, port, _ := net.SplitHostPort(addr)
	return &editorGateway{jobs: s, primary: "http://" + addr, host: net.JoinHostPort("127.0.0.2", port), grants: map[string]editorGrant{}, sessions: map[string]*editorSession{}}
}

func (g *editorGateway) folder(u account, id int64) string {
	if !u.Owner && !u.Developer {
		return ""
	}
	var folder string
	if g.jobs.db.QueryRow(`SELECT w.path FROM workspaces w LEFT JOIN developer_workspaces d ON d.workspace=w.id
 WHERE w.id=? AND coalesce(d.uid,0)=?`, id, u.privateID()).Scan(&folder) != nil || !g.jobs.validFor(folder, u.privateID()) {
		return ""
	}
	return folder
}

func (g *editorGateway) issue(w http.ResponseWriter, r *http.Request) {
	u := actor(r)
	if !u.Owner && !u.Developer {
		fail(w, 403, "Editor access denied.")
		return
	}
	if !g.jobs.editorAvailable() {
		fail(w, 409, "code-server is not installed on this server.")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	folder := g.folder(u, id)
	if err != nil || folder == "" {
		fail(w, 404, "Workspace unavailable.")
		return
	}
	ticket := token()
	g.mu.Lock()
	if len(g.grants) >= 64 {
		g.mu.Unlock()
		fail(w, 429, "Too many editor requests.")
		return
	}
	g.grants[ticket] = editorGrant{user: u, login: sessionID(r), workspace: id, folder: folder}
	g.mu.Unlock()
	time.AfterFunc(30*time.Second, func() { g.mu.Lock(); delete(g.grants, ticket); g.mu.Unlock() })
	respond(w, 201, map[string]string{"ticket": ticket})
}

func (g *editorGateway) authorized(grant editorGrant) bool {
	u, err := g.jobs.auth.currentDigest(grant.login)
	return err == nil && u == grant.user && g.jobs.editorAvailable() && g.folder(u, grant.workspace) == grant.folder
}

func (g *editorGateway) open(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || r.Header.Get("Origin") != g.primary {
		http.Error(w, "Open the editor from AgentGate.", 403)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if r.ParseForm() != nil {
		http.Error(w, "Invalid editor request.", 400)
		return
	}
	key := r.PostForm.Get("ticket")
	g.mu.Lock()
	grant, ok := g.grants[key]
	delete(g.grants, key)
	g.mu.Unlock()
	if !ok || !g.authorized(grant) {
		http.Error(w, "Editor link expired. Open it again from AgentGate.", 403)
		return
	}
	session, err := g.start(r.Context(), grant)
	if err != nil {
		http.Error(w, "Cannot start the isolated editor. Check the server installation and available resources.", 503)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "agentgate_editor", Value: session.secret, Path: "/" + session.id + "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
	http.Redirect(w, r, "/"+session.id+"/?folder=/project", http.StatusSeeOther)
}

func (g *editorGateway) start(ctx context.Context, grant editorGrant) (*editorSession, error) {
	// Serialize launches without blocking requests to already running editors.
	g.launching.Lock()
	defer g.launching.Unlock()
	g.mu.Lock()
	for _, s := range g.sessions {
		if s.ctx.Err() == nil && s.workspace == grant.workspace && s.user == grant.user && subtle.ConstantTimeCompare(s.login, grant.login) == 1 {
			g.mu.Unlock()
			return s, nil
		}
	}
	limit := len(g.sessions) >= 4
	g.mu.Unlock()
	if limit {
		return nil, editor.ErrUnavailable
	}
	start := g.jobs.cfg.startEditor
	if start == nil {
		start = editor.Start
	}
	worker, err := start(ctx, grant.folder, grant.user.Developer)
	if err != nil {
		return nil, err
	}
	if !g.authorized(grant) {
		worker.Close()
		return nil, editor.ErrUnavailable
	}
	s := &editorSession{editorGrant: grant, id: token(), secret: token(), worker: worker}
	s.ctx, s.cancel = context.WithCancel(context.Background())
	s.proxy = s.reverseProxy(g.host)
	g.mu.Lock()
	g.sessions[s.id] = s
	g.mu.Unlock()
	go g.watch(s)
	return s, nil
}

func (g *editorGateway) watch(s *editorSession) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	defer func() {
		s.cancel()
		s.worker.Close()
		g.mu.Lock()
		delete(g.sessions, s.id)
		g.mu.Unlock()
	}()
	for {
		select {
		case <-s.worker.Done:
			return
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			if !g.authorized(s.editorGrant) {
				return
			}
		}
	}
}

func (g *editorGateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.URL.Path == "/open" {
		g.open(w, r)
		return
	}
	origin := r.Header.Get("Origin")
	if (origin != "" && origin != "http://"+g.host) || (origin == "" && r.Method != "GET" && r.Method != "HEAD") ||
		(r.Header.Get("Sec-Fetch-Site") == "cross-site" && r.Header.Get("Sec-Fetch-Mode") != "navigate") {
		http.Error(w, "Local editor requests only.", 403)
		return
	}
	id, rest, ok := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	if !ok || strings.Contains(rest, "\\") {
		http.NotFound(w, r)
		return
	}
	g.mu.Lock()
	s := g.sessions[id]
	g.mu.Unlock()
	cookie, err := r.Cookie("agentgate_editor")
	if s == nil || err != nil || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(s.secret)) != 1 {
		http.Error(w, "Open the editor again from AgentGate.", 403)
		return
	}
	if s.ctx.Err() != nil || !g.authorized(s.editorGrant) {
		s.cancel()
		http.Error(w, "Editor access expired.", 403)
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	stop := context.AfterFunc(s.ctx, cancel)
	defer stop()
	r = r.WithContext(ctx)
	r.URL.Path = "/" + rest
	r.URL.RawPath = ""
	s.proxy.ServeHTTP(w, r)
}

func (s *editorSession) reverseProxy(host string) http.Handler {
	transport := &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) { return s.worker.Dial(ctx) }}
	return &httputil.ReverseProxy{Transport: transport, Rewrite: func(p *httputil.ProxyRequest) {
		p.Out.URL.Scheme = "http"
		p.Out.URL.Host = host
		p.Out.Host = host
		p.Out.Header.Del("Cookie")
		p.Out.Header.Del("Authorization")
		p.Out.Header.Set("X-Forwarded-Host", host)
		p.Out.Header.Set("X-Forwarded-Proto", "http")
	}, ModifyResponse: func(r *http.Response) error {
		r.Header.Del("Set-Cookie")
		r.Header.Set("X-Frame-Options", "SAMEORIGIN")
		r.Header.Set("Cache-Control", "no-store")
		r.Header.Set("Referrer-Policy", "no-referrer")
		return nil
	}, ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
		http.Error(w, "Editor stopped. Open it again from AgentGate.", 502)
	}}
}
