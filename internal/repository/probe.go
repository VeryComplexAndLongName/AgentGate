package repository

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// Probe travels only on the private worker socket.
type Probe struct{ Origin, Repository, Username, Token string }

type Access struct {
	Groups *Permissions `json:"groups,omitempty"`
	Token  string       `json:"token"`
	Read   string       `json:"read"`
	Write  string       `json:"write"`
}

var unknown = Access{nil, "unknown", "unknown", "unknown"}

func (p Probe) ValidRepository() bool {
	parts := strings.Split(strings.TrimSuffix(p.Repository, ".git"), "/")
	if len(parts) < 2 || len(parts) > 21 || len(parts) > 2 && p.Origin != GitLab || len(p.Repository) > 1024 {
		return false
	}
	for _, part := range parts {
		if !ValidName(part) || p.Origin == GitLab && (strings.Contains(part, "..") || strings.HasSuffix(part, ".git")) {
			return false
		}
	}
	return true
}

func (cfg Config) CheckAccess(ctx context.Context, p Probe) Access {
	if cfg.Check() != nil || p.Origin == "" || (p.Origin != GitHub && p.Origin != GitLab && p.Origin != cfg.Gitea) || p.Token == "" || ValidateCredentials(p.Origin, p.Username, p.Token) != nil || (p.Repository != "" && !p.ValidRepository()) {
		return unknown
	}
	ctx, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()
	if cfg.Socket != "" {
		c, e := (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, "unix", cfg.Socket)
		if e != nil {
			return unknown
		}
		defer c.Close()
		deadline, _ := ctx.Deadline()
		c.SetDeadline(deadline)
		if json.NewEncoder(c).Encode(workerRequest{Probe: &p, Gitea: cfg.Gitea}) != nil {
			return unknown
		}
		return readAccess(c)
	}
	if p.Origin == cfg.Gitea && cfg.Relay != "" {
		return cfg.relayCheck(ctx, p)
	}
	return p.direct(ctx, http.DefaultTransport)
}

// Accept only known states, even if a companion returns a provider error page.
func readAccess(r io.Reader) Access {
	var a Access
	if json.NewDecoder(io.LimitReader(r, 1024)).Decode(&a) != nil {
		return unknown
	}
	switch a.Token {
	case "valid", "invalid", "unknown":
	default:
		return unknown
	}
	switch a.Read {
	case "allowed", "denied", "unknown":
	default:
		return unknown
	}
	switch a.Write {
	case "allowed", "denied", "unknown", "blocked":
	default:
		return unknown
	}
	if a.Groups != nil && !a.Groups.valid() {
		return unknown
	}
	return a
}

func clientForCheck(t http.RoundTripper) *http.Client {
	return &http.Client{Transport: t, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func (cfg Config) relayTransport() *http.Transport {
	roots := x509.NewCertPool()
	pem, e := os.ReadFile(cfg.CA)
	if e != nil || !roots.AppendCertsFromPEM(pem) {
		return nil
	}
	pair, e := tls.LoadX509KeyPair(cfg.CA+".crt", cfg.CA+".key")
	if e != nil {
		return nil
	}
	return &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12}}
}

func (cfg Config) relayCheck(ctx context.Context, p Probe) Access {
	t := cfg.relayTransport()
	if t == nil {
		return unknown
	}
	defer t.CloseIdleConnections()
	req, e := http.NewRequestWithContext(ctx, "GET", cfg.Relay+"/agentgate/check", nil)
	if e != nil {
		return unknown
	}
	req.SetBasicAuth(p.Username, p.Token)
	req.Header.Set("X-AgentGate-Origin", p.Origin)
	req.Header.Set("X-AgentGate-Repository", p.Repository)
	client := clientForCheck(t)
	client.Timeout = 17 * time.Second
	res, e := client.Do(req)
	if e != nil {
		return unknown
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return unknown
	}
	return readAccess(res.Body)
}

// RelayAccess is a fixed diagnostic, never a proxy to caller-selected API paths.
func RelayAccess(ctx context.Context, origin string, r *http.Request, allowPush bool) (Access, bool) {
	user, token, ok := r.BasicAuth()
	p := Probe{origin, r.Header.Get("X-AgentGate-Repository"), user, token}
	if origin == GitLab || !ok || token == "" || r.Header.Get("X-AgentGate-Origin") != origin || ValidateCredentials(origin, user, token) != nil || (p.Repository != "" && !p.ValidRepository()) {
		return unknown, false
	}
	a := p.inspect(ctx, clientForCheck(http.DefaultTransport), allowPush)
	return a, true
}

func (p Probe) direct(ctx context.Context, t http.RoundTripper) Access {
	return p.inspect(ctx, clientForCheck(t), true)
}

func (p Probe) inspect(ctx context.Context, client *http.Client, allowPush bool) Access {
	if p.Origin == GitLab {
		return p.gitlabAccess(ctx, client)
	}
	a := unknown
	endpoint, auth := p.Origin+"/api/v1/user", "token "+p.Token
	if p.Origin == GitHub {
		endpoint, auth = "https://api.github.com/user", "Bearer "+p.Token
	}
	req, e := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if e != nil {
		return a
	}
	req.Header.Set("Authorization", auth)
	scopes := ""
	if res, e := client.Do(req); e == nil {
		var identity struct{ Login string }
		switch res.StatusCode {
		case 200:
			if json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&identity) == nil && identity.Login != "" {
				a.Token = "valid"
				scopes = res.Header.Get("X-OAuth-Scopes")
			}
		case 401:
			a.Token = "invalid"
		}
		res.Body.Close()
	}
	if p.Repository == "" || a.Token == "invalid" {
		return a
	}
	a.Read = p.discover(ctx, client, "git-upload-pack")
	if allowPush {
		a.Write = p.discover(ctx, client, "git-receive-pack")
	} else {
		a.Write = "blocked"
	}
	if a.Token == "valid" {
		a.Groups = p.permissions(ctx, client, scopes, allowPush)
	}
	return a
}

// Discover the Git services without uploading a pack or changing refs.
func (p Probe) discover(ctx context.Context, client *http.Client, service string) string {
	url := p.Origin + "/" + strings.TrimSuffix(p.Repository, ".git") + ".git/info/refs?service=" + service
	req, e := http.NewRequestWithContext(ctx, "GET", url, nil)
	if e != nil {
		return "unknown"
	}
	user := p.Username
	if user == "" {
		user = "x-access-token"
		if p.Origin == GitLab {
			user = "oauth2"
		}
	}
	req.SetBasicAuth(user, p.Token)
	res, e := client.Do(req)
	if e != nil {
		return "unknown"
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 200:
		if res.Header.Get("Content-Type") == "application/x-"+service+"-advertisement" {
			return "allowed"
		}
	case 401, 403, 404:
		return "denied"
	}
	return "unknown"
}
