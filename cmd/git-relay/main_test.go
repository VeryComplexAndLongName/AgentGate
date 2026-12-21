package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPrivateCheck(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("unexpected mutation")
		}
		switch r.URL.RequestURI() {
		case "/api/v1/user":
			w.Write([]byte(`{"login":"demo"}`))
		case "/api/v1/repos/org/demo", "/api/v1/repos/org/demo/pulls?limit=1&per_page=1", "/api/v1/repos/org/demo/actions/runs?limit=1&per_page=1", "/api/v1/repos/org/demo/branches?limit=1&per_page=1", "/api/v1/repos/org/demo/issues/comments?limit=1&per_page=1":
			w.Write([]byte("[]"))
		case "/org/demo.git/info/refs?service=git-upload-pack":
			w.Header().Set("Content-Type", "application/x-git-upload-pack-advertisement")
		default:
			t.Error("unexpected upstream path")
		}
	}))
	defer server.Close()
	relay := handler(server.URL, false)
	req := httptest.NewRequest("GET", "/agentgate/check", nil)
	assert := func(code int, body string) {
		t.Helper()
		w := httptest.NewRecorder()
		relay.ServeHTTP(w, req)
		if w.Code != code || !strings.Contains(w.Body.String(), body) || strings.Contains(w.Body.String(), "test-only") {
			t.Fatal("unexpected relay result", w.Code)
		}
	}
	assert(403, "")
	req.SetBasicAuth("sample", "test-only")
	assert(403, "")
	req.Header.Set("X-AgentGate-Origin", server.URL)
	req.Header.Set("X-AgentGate-Repository", "../x")
	assert(403, "")
	req.Header.Set("X-AgentGate-Repository", "org/demo")
	assert(200, `"token":"valid","read":"allowed","write":"blocked"}`)
}
func TestReadOnly(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("Cookie") != "" {
			t.Error("cookie forwarded")
		}
		w.Header().Set("Content-Type", "application/x-git-upload-pack-advertisement")
		w.Write([]byte("git"))
	}))
	defer server.Close()
	relay := handler(server.URL, false)
	for _, path := range []string{"/", "/api/v1/users", "/org/repo.git/info/refs?service=git-receive-pack", "/o/r.git/git-receive-pack", "/../repo.git/info/refs?service=git-upload-pack", "/org/repo.git/info/refs?service=git-upload-pack"} {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("Cookie", "private")
		w := httptest.NewRecorder()
		relay.ServeHTTP(w, req)
		if w.Code != 403 && w.Body.String() != "git" {
			t.Error(path)
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
}
func TestPushOptIn(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			w.Header().Set("Content-Type", "application/x-git-receive-pack-result")
		} else {
			w.Header().Set("Content-Type", "application/x-git-receive-pack-advertisement")
		}
		w.Write([]byte("git"))
	}))
	defer server.Close()
	for _, enabled := range []bool{false, true} {
		for _, auth := range []bool{false, true} {
			for _, method := range []string{"GET", "POST"} {
				path := "/org/project.git/info/refs?service=git-receive-pack"
				if method == "POST" {
					path = "/org/project.git/git-receive-pack"
				}
				req := httptest.NewRequest(method, path, nil)
				if auth {
					req.SetBasicAuth("test", "temporary")
				}
				req.Header.Set("Content-Type", "application/x-git-receive-pack-request")
				w := httptest.NewRecorder()
				handler(server.URL, enabled).ServeHTTP(w, req)
				if (w.Code == 200) != (enabled && auth) {
					t.Fatal(enabled, auth, method, w.Code)
				}
			}
		}
	}
}
