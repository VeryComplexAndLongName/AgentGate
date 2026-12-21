package repository

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type checkRoundTrip func(*http.Request) *http.Response

func (rt checkRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return rt(r), nil }

func TestGitHubProbe(t *testing.T) {
	for _, tc := range []struct {
		code int
		repo string
		want Access
	}{
		{401, "team/app", Access{nil, "invalid", "unknown", "unknown"}},
		{403, "", unknown},
		{200, "", Access{nil, "valid", "unknown", "unknown"}},
		{200, "team/app.git", Access{nil, "valid", "allowed", "allowed"}},
	} {
		p := Probe{GitHub, tc.repo, "", "sample-token"}
		rt := checkRoundTrip(func(r *http.Request) *http.Response {
			w := httptest.NewRecorder()
			if r.Method != "GET" {
				t.Fatal("unexpected mutation")
			}
			switch r.URL.String() {
			case "https://api.github.com/user":
				if r.Header.Get("Authorization") != "Bearer sample-token" {
					t.Fatal("identity header")
				}
				w.WriteHeader(tc.code)
				w.WriteString(`{"login":"sample"}`)
			case "https://github.com/team/app.git/info/refs?service=git-upload-pack", "https://github.com/team/app.git/info/refs?service=git-receive-pack":
				user, pw, _ := r.BasicAuth()
				if user != "x-access-token" || pw != "sample-token" || tc.code == 401 {
					t.Fatal("git header or unexpected call")
				}
				w.Header().Set("Content-Type", "application/x-"+r.URL.Query().Get("service")+"-advertisement")
			case "https://api.github.com/repos/team/app", "https://api.github.com/repos/team/app/pulls?limit=1&per_page=1", "https://api.github.com/repos/team/app/actions/runs?limit=1&per_page=1", "https://api.github.com/repos/team/app/branches?limit=1&per_page=1", "https://api.github.com/repos/team/app/issues/comments?limit=1&per_page=1":
				w.WriteString("[]")
			default:
				t.Fatal("wrong destination")
			}
			return w.Result()
		})
		got := p.direct(t.Context(), rt)
		if tc.code == 200 && tc.repo != "" {
			if got.Groups == nil || got.Groups.Pulls.Read != "allowed" || got.Groups.Pulls.Write != "unknown" {
				t.Fatal("permissions")
			}
			got.Groups = nil
		}
		if got != tc.want {
			t.Fatal(got)
		}
	}
}

func TestWorkerRefusesRedirects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			t.Error("followed redirect")
		}
		if r.URL.Query().Get("service") == "git-upload-pack" {
			io.WriteString(w, "login form")
			return
		}
		http.Redirect(w, r, "/redirect", 302)
	}))
	defer server.Close()
	cfg := Config{Gitea: server.URL}
	var in, out bytes.Buffer
	p := Probe{server.URL, "org/project", "demo", "test-only"}
	if json.NewEncoder(&in).Encode(workerRequest{Probe: &p, Gitea: p.Origin}) != nil || cfg.Serve(&in, &out) != nil || readAccess(&out) != unknown {
		t.Fatal("unexpected worker response")
	}
	if readAccess(strings.NewReader(`{"token":"test-only","read":"allowed","write":"allowed"}`)) != unknown {
		t.Fatal("untrusted status")
	}
}
