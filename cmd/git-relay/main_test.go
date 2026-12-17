package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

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
