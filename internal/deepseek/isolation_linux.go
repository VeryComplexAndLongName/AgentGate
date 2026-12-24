package deepseek

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/VeryComplexAndLongName/AgentGate/internal/agent"
)

const nodeRoot = "/opt/agentgate/node"
const harness = "/opt/agentgate/deepseek"
const cli = harness + "/node_modules/.bin/dsh"

var unavailable = errors.New("The isolated DeepSeek worker is unavailable. Check Bubblewrap and the server runtime.")

func IsolationAvailable() bool {
	for _, name := range []string{"/usr/bin/bwrap", nodeRoot + "/bin/node", cli} {
		if info, err := os.Stat(name); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
			return false
		}
	}
	return true
}

// Only the project's directories and a per-turn Unix socket cross the
// namespace boundary. The broker and the real credential remain outside.
func RunIsolated(ctx context.Context, key string, r agent.Request, decisions <-chan agent.Decision) error {
	if !IsolationAvailable() {
		return unavailable
	}
	exe, err := os.Executable()
	if err != nil {
		return unavailable
	}
	home := filepath.Join(filepath.Dir(r.Folder), "home")
	if err = os.MkdirAll(home, 0700); err != nil {
		return unavailable
	}
	if resolved, err := filepath.EvalSymlinks(home); err != nil || resolved != home {
		return unavailable
	}
	tmp, err := os.MkdirTemp("", "ag-broker-")
	if err != nil {
		return unavailable
	}
	defer os.RemoveAll(tmp)
	socket := filepath.Join(tmp, "broker")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		return unavailable
	}
	ticket := nonce()
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, MaxHeaderBytes: 16384, Handler: broker(ctx, key, ticket, providerClient(), r.Preview)}
	go server.Serve(listener)
	defer server.Close()
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return unavailable
	}
	parent := os.NewFile(uintptr(fds[0]), "acp-parent")
	child := os.NewFile(uintptr(fds[1]), "acp-child")
	defer child.Close()
	conn, err := net.FileConn(parent)
	parent.Close()
	if err != nil {
		return unavailable
	}
	defer conn.Close()
	cmd := exec.CommandContext(ctx, "/usr/bin/bwrap", "--unshare-all", "--die-with-parent", "--new-session", "--cap-drop", "ALL",
		"--clearenv", "--ro-bind", "/usr", "/usr", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64",
		"--ro-bind", nodeRoot, nodeRoot, "--ro-bind", harness, harness, "--ro-bind", exe, "/bridge",
		"--ro-bind", socket, "/broker", "--bind", r.Folder, "/project", "--bind", home, "/home",
		"--dev", "/dev", "--proc", "/proc", "--tmpfs", "/tmp", "--chdir", "/project",
		"--setenv", "PATH", nodeRoot+"/bin:/usr/bin", "--setenv", "HOME", "/home",
		"--setenv", "DEEPSEEK_API_KEY", ticket, "/bridge", "-developer-worker")
	cmd.Stdin = child
	cmd.Stdout = child
	if err = cmd.Start(); err != nil {
		return unavailable
	}
	child.Close()
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	r.Folder = "/project"
	r.FileDiff = nil
	r.GitURL = ""
	conn.SetDeadline(time.Now().Add(60 * time.Second))
	return run(ctx, conn, ticket, r, decisions)
}

// The CLI expects a local HTTP endpoint. This bridge runs inside the private
// network namespace and forwards only to the mounted, single-use broker.
func IsolatedWorker() error {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return unavailable
	}
	transport := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", "/broker")
	}}
	proxy := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.URL.Scheme = "http"
		r.URL.Host = "broker"
		r.RequestURI = ""
		resp, err := transport.RoundTrip(r)
		if err != nil {
			w.WriteHeader(502)
			return
		}
		defer resp.Body.Close()
		for name, values := range resp.Header {
			w.Header()[name] = values
		}
		w.WriteHeader(resp.StatusCode)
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
	})}
	go proxy.Serve(l)
	defer proxy.Close()
	cmd := exec.Command(cli, "--profile", "acp")
	cmd.Env = append(os.Environ(), "DEEPSEEK_BASE_URL=http://"+l.Addr().String()+"/anthropic")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	return cmd.Run()
}
