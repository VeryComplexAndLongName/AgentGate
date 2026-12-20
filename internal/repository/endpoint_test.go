package repository

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGitTransportKeepsCredentialPrivate(t *testing.T) {
	const secret = "example-only-token"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if !ok || u != "tester" || p != secret || r.URL.RequestURI() != "/org/project.git/info/refs?service=git-upload-pack" {
			t.Error("wrong request")
		}
		w.Header().Set("Content-Type", "application/x-git-upload-pack-advertisement")
	}))
	defer server.Close()
	cfg := Config{Gitea: server.URL, Root: t.TempDir()}
	auth := Request{Username: "tester", Token: secret, Source: server.URL + "/org/project.git"}
	args, env, _, closeTransport, err := cfg.transport(t.Context(), auth, false)
	if err != nil {
		t.Fatal(err)
	}
	defer closeTransport()
	command := strings.Join(append(args, env...), " ")
	if strings.Contains(command, secret) || strings.Contains(command, base64.StdEncoding.EncodeToString([]byte("tester:"+secret))) {
		t.Fatal("provider secret in git process")
	}
	var url string
	for _, s := range env {
		if strings.HasPrefix(s, "GIT_CONFIG_KEY_0=url.") {
			url = strings.TrimSuffix(strings.TrimPrefix(s, "GIT_CONFIG_KEY_0=url."), ".insteadOf")
		}
	}
	for path, code := range map[string]int{"/info/refs?service=git-upload-pack": 200, "/info/refs?service=git-receive-pack": 403, "/api/v1/user": 403, "/other/repo.git/info/refs?service=git-upload-pack": 403} {
		resp, e := http.Get(url + path)
		if e != nil {
			t.Fatal(e)
		}
		resp.Body.Close()
		if resp.StatusCode != code {
			t.Fatal("unexpected service response")
		}
	}
}
