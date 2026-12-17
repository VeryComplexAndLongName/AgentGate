// Package deepseek runs one ACP turn through the private dsh worker.
package deepseek

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"time"
)

const endpoint = "https://api.deepseek.com/anthropic/v1/messages"

func nonce() string {
	var buf [24]byte
	rand.Read(buf[:])
	return hex.EncodeToString(buf[:])
}

// Give dsh a temporary capability. The persistent key never reaches the worker,
// repository commands, URLs or ACP session logs.
func broker(ctx context.Context, key, ticket string, client *http.Client) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ctx.Err() != nil || r.Method != "POST" || r.URL.Path != "/anthropic/v1/messages" || r.Header.Get("Origin") != "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("x-api-key")), []byte(ticket)) != 1 {
			w.WriteHeader(403)
			return
		}
		sub, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
		defer cancel()
		stop := context.AfterFunc(ctx, cancel)
		defer stop()
		request, _ := http.NewRequestWithContext(sub, "POST", endpoint, http.MaxBytesReader(w, r.Body, 32<<20))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("X-Api-Key", key)
		for _, h := range []string{"Anthropic-Version", "Anthropic-Beta", "Accept"} {
			if v := r.Header.Get(h); v != "" {
				request.Header.Set(h, v)
			}
		}
		resp, err := client.Do(request)
		if err != nil {
			w.WriteHeader(502)
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Cache-Control", "no-store")
		if resp.StatusCode != 200 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(resp.StatusCode)
			io.WriteString(w, "{\"type\":\"error\",\"error\":{\"type\":\"api_error\",\"message\":\"Check DeepSeek API access, quota and balance.\"}}")
			return
		}
		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		buf := make([]byte, 16384)
		for {
			n, e := resp.Body.Read(buf)
			if n > 0 {
				if _, err = w.Write(buf[:n]); err != nil {
					return
				}
				http.NewResponseController(w).Flush()
			}
			if e != nil {
				return
			}
		}
	})
}
func serve(ctx context.Context, key string) (string, func(), error) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	ticket := nonce()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, MaxHeaderBytes: 16384, Handler: broker(ctx, key, ticket, client)}
	go server.Serve(l)
	return l.Addr().String() + " " + ticket + "\n", func() { server.Close() }, nil
}
