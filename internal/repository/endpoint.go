package repository

import (
	"context"
	"crypto/rand"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// Keep provider secrets out of Git (including its environment, helpers and
// diagnostics). One listener serves exactly one repository and Git service.
func (cfg Config) gitEndpoint(ctx context.Context, auth Request, push, relay bool) (string, func(), error) {
	if cfg.Normalize(&auth) != nil {
		return "", nil, unavailable
	}
	target := auth.Source
	transport := &http.Transport{}
	if relay {
		transport = cfg.relayTransport()
		if transport == nil {
			return "", nil, unavailable
		}
		target = cfg.Relay + strings.TrimPrefix(auth.Source, cfg.Gitea)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", nil, unavailable
	}
	client := &http.Client{Transport: transport, Timeout: Timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	prefix := "/" + rand.Text() + ".git"
	service := "git-upload-pack"
	if push {
		service = "git-receive-pack"
	}
	if auth.Username == "" {
		auth.Username = "x-access-token"
		if strings.HasPrefix(auth.Source, GitLab+"/") {
			auth.Username = "oauth2"
		}
	}
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 10 * time.Second}
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		discovery := r.Method == "GET" && r.RequestURI == prefix+"/info/refs?service="+service
		post := r.Method == "POST" && r.RequestURI == prefix+"/"+service && r.Header.Get("Content-Type") == "application/x-"+service+"-request"
		if ctx.Err() != nil || (!discovery && !post) || r.Header.Get("Origin") != "" {
			w.WriteHeader(403)
			return
		}
		var body io.Reader
		expected := "application/x-" + service + "-advertisement"
		if post {
			body = r.Body
			expected = "application/x-" + service + "-result"
		}
		req, e := http.NewRequestWithContext(r.Context(), r.Method, target+strings.TrimPrefix(r.RequestURI, prefix), body)
		if e != nil {
			w.WriteHeader(502)
			return
		}
		if post {
			req.ContentLength = r.ContentLength
		}
		for _, k := range []string{"Git-Protocol", "Content-Type", "Content-Encoding", "User-Agent"} {
			if v := r.Header.Get(k); v != "" {
				req.Header.Set(k, v)
			}
		}
		if auth.Token != "" {
			req.SetBasicAuth(auth.Username, auth.Token)
		}
		res, e := client.Do(req)
		if e != nil {
			w.WriteHeader(502)
			return
		}
		defer res.Body.Close()
		if res.StatusCode != 200 || res.Header.Get("Content-Type") != expected {
			w.WriteHeader(502)
			return
		}
		w.Header().Set("Content-Type", expected)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = io.Copy(w, res.Body)
	})
	go server.Serve(listener)
	return "http://" + listener.Addr().String() + prefix, func() { server.Close(); transport.CloseIdleConnections() }, nil
}
