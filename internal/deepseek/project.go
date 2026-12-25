package deepseek

import (
	"context"
	"crypto/subtle"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/agent"
	"github.com/VeryComplexAndLongName/AgentGate/internal/codex"
)

// The private Codex worker authenticates only to this turn's broker.
func projectBroker(ctx context.Context, key, ticket string, client *http.Client) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ctx.Err() != nil || r.Method != "POST" || r.URL.Path != "/v1/responses" || r.URL.RawQuery != "" || r.Header.Get("Origin") != "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+ticket)) != 1 {
			w.WriteHeader(403)
			return
		}
		sub, cancel := context.WithTimeout(r.Context(), 30*time.Minute)
		defer cancel()
		stop := context.AfterFunc(ctx, cancel)
		defer stop()
		request, _ := http.NewRequestWithContext(sub, "POST", "https://api.openai.com/v1/responses", http.MaxBytesReader(w, r.Body, 32<<20))
		request.Header.Set("Authorization", "Bearer "+key)
		request.Header.Set("Content-Type", "application/json")
		if value := r.Header.Get("Content-Encoding"); value == "zstd" {
			request.Header.Set("Content-Encoding", value)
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
			io.WriteString(w, `{"error":{"message":"Check the OpenAI project key, model and quota."}}`)
			return
		}
		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		buf := make([]byte, 16384)
		for {
			n, err := resp.Body.Read(buf)
			if n > 0 {
				if _, e := w.Write(buf[:n]); e != nil {
					return
				}
				http.NewResponseController(w).Flush()
			}
			if err != nil {
				return
			}
		}
	})
}

const projectCLI = "/opt/agentgate/codex/bin-root/bin/codex"
const ownerSocket = "/run/agentgate-project-codex.sock"

func projectCommand(addr string) *exec.Cmd {
	return exec.Command(projectCLI, "app-server", "--listen", "stdio://",
		"-c", `forced_login_method="api"`,
		"-c", `web_search="disabled"`,
		"-c", "features.apps=false",
		"-c", `model_provider="agentgate"`,
		"-c", `model_providers.agentgate.name="AgentGate"`,
		"-c", "model_providers.agentgate.requires_openai_auth=true",
		"-c", "model_providers.agentgate.supports_websockets=false",
		"-c", `model_providers.agentgate.base_url="http://`+addr+`/v1"`)
}

// The owner worker runs under agworker, separate from the subscription
// profile. The activation socket carries a port and a one-turn ticket.
func OwnerProjectReady() bool {
	info, err := os.Stat(ownerSocket)
	return err == nil && info.Mode()&os.ModeSocket != 0
}
func OwnerProjectWorker() error {
	return ownerProjectWorker(os.Stdin, os.Stdout)
}
func ownerProjectWorker(input io.Reader, output io.Writer) error {
	var port uint16
	if _, err := fmt.Fscanln(input, &port); err != nil || port == 0 {
		return fmt.Errorf("Invalid broker port")
	}
	cmd := projectCommand("127.0.0.1:" + strconv.Itoa(int(port)))
	cmd.Stdin = input
	cmd.Stdout = output
	return cmd.Run()
}
func RunOwnerProject(ctx context.Context, key string, r agent.Request, decisions <-chan agent.Decision) error {
	return runOwnerProject(ctx, key, r, decisions, ownerSocket)
}
func runOwnerProject(ctx context.Context, key string, r agent.Request, decisions <-chan agent.Decision, socket string) error {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	ticket := nonce()
	server := &http.Server{Handler: projectBroker(ctx, key, ticket, providerClient()), ReadHeaderTimeout: 5 * time.Second, MaxHeaderBytes: 16384}
	go server.Serve(l)
	defer server.Close()
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", socket)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err = fmt.Fprintln(conn, l.Addr().(*net.TCPAddr).Port); err != nil {
		return err
	}
	client, err := codex.ConnectProject(conn, ticket)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.Run(ctx, r, decisions)
}
