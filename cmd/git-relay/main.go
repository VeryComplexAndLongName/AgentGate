// git-relay exposes Git smart HTTP with opt-in authenticated receive-pack.
// Use mutual TLS on loopback and forward this listener through SSH.
package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
)

func handler(origin string, allowPush bool) http.Handler {
	client := &http.Client{Timeout: repository.Timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" && r.URL.RequestURI() == "/agentgate/forge" {
			result, ok := repository.RelayForge(r.Context(), origin, r, allowPush)
			if !ok {
				w.WriteHeader(403)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			_ = json.NewEncoder(w).Encode(result)
			return
		}
		if r.Method == "GET" && r.URL.RequestURI() == "/agentgate/check" {
			result, ok := repository.RelayAccess(r.Context(), origin, r, allowPush)
			if !ok {
				w.WriteHeader(403)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			_ = json.NewEncoder(w).Encode(result)
			return
		}
		parts := strings.Split(r.URL.Path, "/")
		if r.URL.RawPath != "" || len(parts) < 4 || !repository.ValidName(parts[1]) || !strings.HasSuffix(parts[2], ".git") || !repository.ValidName(strings.TrimSuffix(parts[2], ".git")) {
			w.WriteHeader(403)
			return
		}
		service := "git-upload-pack"
		if allowPush && r.Header.Get("Authorization") != "" && (r.URL.RawQuery == "service=git-receive-pack" || parts[3] == "git-receive-pack") {
			service = "git-receive-pack"
		}
		discover := r.Method == "GET" && len(parts) == 5 && parts[3] == "info" && parts[4] == "refs" && r.URL.RawQuery == "service="+service
		fetch := r.Method == "POST" && len(parts) == 4 && parts[3] == service && r.URL.RawQuery == "" && r.Header.Get("Content-Type") == "application/x-"+service+"-request"
		if !discover && !fetch {
			w.WriteHeader(403)
			return
		}
		var body io.Reader
		if fetch {
			limit := int64(16 << 20)
			if service == "git-receive-pack" {
				limit = 256 << 20
			}
			body = http.MaxBytesReader(w, r.Body, limit)
		}
		req, err := http.NewRequestWithContext(r.Context(), r.Method, origin+r.URL.RequestURI(), body)
		if err != nil {
			w.WriteHeader(400)
			return
		}
		if fetch {
			req.ContentLength = r.ContentLength
		}
		for _, k := range []string{"Authorization", "Git-Protocol", "Content-Type", "Content-Encoding", "User-Agent"} {
			if v := r.Header.Get(k); v != "" {
				req.Header.Set(k, v)
			}
		}
		resp, err := client.Do(req)
		if err != nil {
			w.WriteHeader(502)
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			w.WriteHeader(502)
			return
		}
		expected := "application/x-" + service + "-result"
		if discover {
			expected = "application/x-" + service + "-advertisement"
		}
		if resp.Header.Get("Content-Type") != expected {
			w.WriteHeader(502)
			return
		}
		w.Header().Set("Content-Type", expected)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = io.Copy(w, resp.Body)
	})
}

func main() {
	origin := flag.String("gitea", "", "trusted Gitea origin")
	ca := flag.String("ca", "", "private relay CA certificate")
	cert := flag.String("cert", "", "relay certificate")
	key := flag.String("key", "", "relay private key")
	allowPush := flag.Bool("allow-push", false, "allow authenticated Git receive-pack")
	flag.Parse()
	cfg := repository.Config{Gitea: *origin}
	if *origin == "" || cfg.Check() != nil {
		log.Fatal("invalid origin")
	}
	roots := x509.NewCertPool()
	data, err := os.ReadFile(*ca)
	if err != nil || !roots.AppendCertsFromPEM(data) {
		log.Fatal("invalid CA")
	}
	s := http.Server{Addr: "127.0.0.1:18789", Handler: handler(*origin, *allowPush), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: repository.Timeout, WriteTimeout: repository.Timeout, IdleTimeout: 30 * time.Second, TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12, ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: roots}}
	log.Fatal(s.ListenAndServeTLS(*cert, *key))
}
