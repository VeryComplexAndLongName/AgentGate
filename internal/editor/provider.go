package editor

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// The host side never accepts an arbitrary destination or forwards HTTP
// headers. TLS is negotiated directly between the client and the provider.
func providerAllowed(role, authority string) bool {
	switch authority {
	case "api.deepseek.com:443":
		return role == "owner" || role == "developer"
	case "api.openai.com:443", "auth.openai.com:443", "chatgpt.com:443":
		return role == "owner" || role == "subscription"
	}
	return false
}

func publicAddress(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	if ip.Is4() {
		b := ip.As4()
		return b[0] != 0 && b[0] != 127 && !(b[0] == 100 && b[1] >= 64 && b[1] <= 127) &&
			!(b[0] == 192 && b[1] == 0) && !(b[0] == 192 && b[1] == 88 && b[2] == 99) &&
			!(b[0] == 198 && (b[1] == 18 || b[1] == 19 || (b[1] == 51 && b[2] == 100))) &&
			!(b[0] == 203 && b[1] == 0 && b[2] == 113) && b[0] < 224
	}
	return ip.As16()[0]&0xe0 == 0x20 && !netip.MustParsePrefix("2001:db8::/32").Contains(ip)
}

func connectProvider(ctx context.Context, authority string) (net.Conn, error) {
	host, _, err := net.SplitHostPort(authority)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	for _, addr := range addresses {
		if !publicAddress(addr) {
			continue
		}
		conn, err := (&net.Dialer{Timeout: 4 * time.Second}).DialContext(ctx, "tcp", net.JoinHostPort(addr.String(), "443"))
		if err == nil {
			return conn, nil
		}
	}
	return nil, ErrUnavailable
}

func relay(a, b net.Conn, source io.Reader) {
	defer a.Close()
	defer b.Close()
	go func() { io.Copy(b, source); b.Close() }()
	io.Copy(a, b)
}

func providerHandler(ctx context.Context, role string) http.Handler {
	slots := make(chan struct{}, 32)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect || r.RequestURI != r.Host || !providerAllowed(role, r.RequestURI) {
			http.Error(w, "Only approved HTTPS providers are available.", http.StatusForbidden)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "Too many connections.", 429)
			return
		}
		remote, err := connectProvider(ctx, r.RequestURI)
		if err != nil {
			http.Error(w, "Provider unavailable.", 502)
			return
		}
		defer remote.Close()
		stop := context.AfterFunc(ctx, func() { remote.Close() })
		defer stop()
		client, buffer, err := http.NewResponseController(w).Hijack()
		if err != nil {
			return
		}
		defer client.Close()
		if _, err = io.WriteString(client, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
			return
		}
		relay(client, remote, buffer)
	})
}

func SubscriptionSocket(ctx context.Context) (string, func(), error) {
	return providerSocket(ctx, "subscription")
}

func providerSocket(ctx context.Context, role string) (string, func(), error) {
	dir, err := os.MkdirTemp("", "ag-editor-provider-")
	if err != nil {
		return "", nil, err
	}
	socket := filepath.Join(dir, "api.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		os.Remove(dir)
		return "", nil, err
	}
	server := &http.Server{Handler: providerHandler(ctx, role), ReadHeaderTimeout: 5 * time.Second, MaxHeaderBytes: 8192}
	go server.Serve(listener)
	return socket, func() { server.Close(); os.Remove(dir) }, nil
}

// Bridge runs inside the private network namespace. The only route out is
// the worker's Unix socket. The editor never receives AgentGate credentials.
func Bridge(args []string) error {
	if len(args) == 0 || args[0] != "/editor/bin/code-server" {
		return ErrUnavailable
	}
	if _, err := os.Stat("/agents.sock"); err == nil {
		if err := installExtension(); err != nil {
			return err
		}
	}
	return RunProxyCommand(exec.Command(args[0], args[1:]...))
}

func RunProxyCommand(cmd *exec.Cmd) error {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()
	go func() {
		for {
			client, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				upstream, err := net.DialTimeout("unix", "/provider.sock", time.Second)
				if err != nil {
					client.Close()
					return
				}
				relay(client, upstream, client)
			}()
		}
	}()
	proxy := "http://" + listener.Addr().String()
	cmd.Env = append(os.Environ(), "HTTPS_PROXY="+proxy, "https_proxy="+proxy, "HTTP_PROXY="+proxy, "http_proxy="+proxy,
		"NO_PROXY=localhost,127.0.0.1,::1", "no_proxy=localhost,127.0.0.1,::1", "NODE_USE_ENV_PROXY=1")
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
