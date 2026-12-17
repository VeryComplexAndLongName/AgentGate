// git-relay exposes only the two read operations of Git smart HTTP.
// Use mutual TLS on loopback and forward this listener through SSH.
package main

import (
	"crypto/tls"
	"crypto/x509"
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/repository"
)

func handler(origin string) http.Handler {
	client := &http.Client{Timeout: repository.Timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(r.URL.Path, "/")
		if r.URL.RawPath != "" || len(parts) < 4 || !repository.ValidName(parts[1]) || !strings.HasSuffix(parts[2], ".git") || !repository.ValidName(strings.TrimSuffix(parts[2], ".git")) {
			w.WriteHeader(403)
			return
		}
		discover := r.Method == "GET" && len(parts) == 5 && parts[3] == "info" && parts[4] == "refs" && r.URL.RawQuery == "service=git-upload-pack"
		fetch := r.Method == "POST" && len(parts) == 4 && parts[3] == "git-upload-pack" && r.URL.RawQuery == "" && r.Header.Get("Content-Type") == "application/x-git-upload-pack-request"
		if !discover && !fetch {
			w.WriteHeader(403)
			return
		}
		var body io.Reader
		if fetch {
			body = http.MaxBytesReader(w, r.Body, 16<<20)
		}
		req, err := http.NewRequestWithContext(r.Context(), r.Method, origin+r.URL.RequestURI(), body)
		if err != nil {
			w.WriteHeader(400)
			return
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
		expected := "application/x-git-upload-pack-result"
		if discover {
			expected = "application/x-git-upload-pack-advertisement"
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
	s := http.Server{Addr: "127.0.0.1:18789", Handler: handler(*origin), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: repository.Timeout, WriteTimeout: repository.Timeout, IdleTimeout: 30 * time.Second, TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12, ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: roots}}
	log.Fatal(s.ListenAndServeTLS(*cert, *key))
}
