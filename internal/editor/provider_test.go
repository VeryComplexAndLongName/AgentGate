package editor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestProviderScope(t *testing.T) {
	for _, caseData := range []struct {
		role, host string
		allowed    bool
	}{
		{"subscription", "chatgpt.com:443", true}, {"subscription", "auth.openai.com:443", true}, {"subscription", "api.deepseek.com:443", false},
		{"owner", "api.openai.com:443", true}, {"owner", "chatgpt.com:443", true}, {"owner", "auth.openai.com:443", true},
		{"owner", "api.deepseek.com:443", true}, {"developer", "api.deepseek.com:443", true}, {"developer", "api.openai.com:443", false},
		{"owner", "api.openai.com:80", false}, {"owner", "api.deepseek.com.invalid:443", false},
		{"owner", "127.0.0.1:443", false}, {"owner", "[::1]:443", false}, {"owner", "api.openai.com:443@other:443", false},
	} {
		if providerAllowed(caseData.role, caseData.host) != caseData.allowed {
			t.Errorf("unexpected access for %s %s", caseData.role, caseData.host)
		}
	}
	for _, raw := range []string{"127.0.0.1", "10.0.0.1", "192.168.1.1", "172.16.0.1", "169.254.169.254", "100.64.0.1", "::1", "fc00::1", "::ffff:127.0.0.1"} {
		if publicAddress(netip.MustParseAddr(raw)) {
			t.Errorf("accepted private address %s", raw)
		}
	}
	for _, method := range []string{"GET", "POST", "CONNECT"} {
		r := httptest.NewRequest(method, "http://127.0.0.1:8787/", nil)
		r.Host = "api.deepseek.com:443"
		w := httptest.NewRecorder()
		providerHandler(context.Background(), "owner").ServeHTTP(w, r)
		if w.Code != http.StatusForbidden {
			t.Fatalf("accepted %s %d", method, w.Code)
		}
	}
}
