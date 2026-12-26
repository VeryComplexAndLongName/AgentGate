// Package codex speaks newline-delimited App Server v2 JSON-RPC.
// A connection belongs to one operation. Only the server controls its lifetime.
package codex

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"
)

type Object = map[string]any
type packet struct {
	ID     json.RawMessage           `json:"id"`
	Method string                    `json:"method"`
	Params json.RawMessage           `json:"params"`
	Result json.RawMessage           `json:"result"`
	Error  *struct{ Message string } `json:"error"`
}
type Client struct {
	write    *json.Encoder
	inbox    chan packet
	close    func()
	id       int
	project  bool
	personal bool
}

func Connect(socket string) (*Client, error) {
	var in io.Reader
	var out io.Writer
	c := &Client{inbox: make(chan packet, 64)}
	done := make(chan struct{})
	if socket != "" {
		conn, err := net.DialTimeout("unix", socket, 5*time.Second)
		if err != nil {
			return nil, errors.New("Codex worker unavailable")
		}
		in, out = conn, conn
		c.close = func() { close(done); conn.Close() }
	} else {
		cmd := exec.Command("codex", "app-server", "--listen", "stdio://", "-c", "model_provider=\"openai\"", "-c", "forced_login_method=\"chatgpt\"")
		for _, env := range os.Environ() {
			key, _, _ := strings.Cut(env, "=")
			switch strings.ToUpper(key) {
			case "HOME", "USERPROFILE", "PATH", "APPDATA", "LOCALAPPDATA", "SYSTEMROOT", "HOMEPATH", "HOMEDRIVE", "TEMP", "TMP", "TMPDIR", "LANG", "USER", "LOGNAME", "CODEX_HOME", "PATHEXT", "COMSPEC":
				cmd.Env = append(cmd.Env, env)
			}
		}
		return ConnectCommand(cmd)
	}
	return c.initialize(in, out, done)
}

func ConnectCommand(cmd *exec.Cmd) (*Client, error) {
	c := &Client{inbox: make(chan packet, 64)}
	done := make(chan struct{})
	var in io.Reader
	var out io.Writer
	var err error
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, errors.New("Cannot start codex app-server")
	}
	in, out = stdout, stdin
	c.close = func() {
		close(done)
		stdin.Close()
		go func() {
			timer := time.AfterFunc(5*time.Second, func() { _ = cmd.Process.Kill() })
			_ = cmd.Wait()
			timer.Stop()
		}()
	}
	return c.initialize(in, out, done)
}

func ConnectSubscription(conn net.Conn) (*Client, error) {
	done := make(chan struct{})
	c := &Client{inbox: make(chan packet, 64), personal: true, close: func() { close(done); conn.Close() }}
	return c.initialize(conn, conn, done)
}

func ConnectProject(conn net.Conn, ticket string) (*Client, error) {
	done := make(chan struct{})
	c := &Client{inbox: make(chan packet, 64), project: true, close: func() { close(done); conn.Close() }}
	if _, err := c.initialize(conn, conn, done); err != nil {
		return nil, err
	}
	if err := c.call("account/login/start", Object{"type": "apiKey", "apiKey": ticket}, nil); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

func (c *Client) initialize(in io.Reader, out io.Writer, done <-chan struct{}) (*Client, error) {
	c.write = json.NewEncoder(out)
	go func() {
		defer close(c.inbox)
		scan := bufio.NewScanner(in)
		scan.Buffer(make([]byte, 64*1024), 32<<20)
		for scan.Scan() {
			var p packet
			if json.Unmarshal(scan.Bytes(), &p) != nil {
				return
			}
			select {
			case c.inbox <- p:
			case <-done:
				return
			}
		}
	}()
	if err := c.call("initialize", Object{"clientInfo": Object{"name": "agentgate_workbench", "title": "AgentGate Workbench", "version": "0.2.0"}}, nil); err != nil {
		c.Close()
		return nil, err
	}
	if e := c.write.Encode(Object{"method": "initialized"}); e != nil {
		c.Close()
		return nil, e
	}
	return c, nil
}
func (c *Client) Close() { c.close() }
func (c *Client) send(method string, params Object) (string, error) {
	c.id++
	return fmt.Sprint(c.id), c.write.Encode(Object{"id": c.id, "method": method, "params": params})
}
func (c *Client) reject(id json.RawMessage) error {
	return c.write.Encode(Object{"id": id, "error": Object{"code": -32601, "message": "Unsupported client request"}})
}
func (c *Client) call(method string, params Object, result any) error {
	id, err := c.send(method, params)
	if err != nil {
		return err
	}
	timer := time.NewTimer(45 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-timer.C:
			return fmt.Errorf("Codex timeout during %s", method)
		case p, ok := <-c.inbox:
			if !ok {
				return errors.New("Codex disconnected during " + method)
			}
			if p.Method != "" && p.ID != nil {
				if err := c.reject(p.ID); err != nil {
					return err
				}
				continue
			}
			if string(p.ID) != id {
				continue
			}
			if p.Error != nil {
				return fmt.Errorf("Codex rejected %s. Check the CLI account, model and permissions", method)
			}
			if result == nil {
				return nil
			}
			return json.Unmarshal(p.Result, result)
		}
	}
}

type Account struct {
	Type string `json:"type"`
	Plan string `json:"planType"`
}
type Model struct {
	Model   string  `json:"model"`
	Name    string  `json:"displayName"`
	Default bool    `json:"isDefault"`
	Effort  string  `json:"defaultReasoningEffort"`
	Levels  []Level `json:"supportedReasoningEfforts"`
}
type Level struct {
	Effort string `json:"reasoningEffort"`
}

func (c *Client) Account() (Account, error) {
	var response struct{ Account Account }
	err := c.call("account/read", Object{"refreshToken": false}, &response)
	return response.Account, err
}
func (c *Client) Models() ([]Model, error) {
	var resp struct{ Data []Model }
	err := c.call("model/list", Object{"limit": 100, "includeHidden": false}, &resp)
	return resp.Data, err
}

type Device struct {
	URL     string `json:"verificationUrl"`
	Code    string `json:"userCode"`
	LoginID string `json:"loginId"`
}

func (c *Client) Login() (Device, error) {
	var d Device
	err := c.call("account/login/start", Object{"type": "chatgptDeviceCode"}, &d)
	if err == nil && (d.Code == "" || d.LoginID == "" || !strings.HasPrefix(d.URL, "https://auth.openai.com/")) {
		err = errors.New("Unsupported verification response")
	}
	return d, err
}
func (c *Client) WaitLogin(ctx context.Context, id string) bool {
	for {
		select {
		case <-ctx.Done():
			return false
		case p, ok := <-c.inbox:
			if !ok {
				return false
			}
			if p.Method == "account/login/completed" {
				var v struct {
					LoginID string
					Success bool
				}
				if json.Unmarshal(p.Params, &v) == nil && v.LoginID == id {
					return v.Success
				}
			}
		}
	}
}
func (c *Client) Logout() error { return c.call("account/logout", Object{}, nil) }
