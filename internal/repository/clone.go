// Package repository handles Git operations on trusted server checkouts.
package repository

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Root, Gitea, Relay, CA, Socket string
}
type Request struct {
	Source   string `json:"source"`
	Folder   string `json:"folder"`
	Username string `json:"username"`
	Token    string `json:"token"`
}

const GitHub = "https://github.com"
const GitLab = "https://gitlab.com"

// Match the full, canonical origin before resolving any saved credential.
func (cfg Config) Origin(source string) string {
	for _, host := range []string{GitHub, GitLab, cfg.Gitea} {
		if host != "" && strings.HasPrefix(source, host+"/") {
			return host
		}
	}
	return ""
}

var segment = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,119}$`)

func ValidName(s string) bool {
	return segment.MatchString(s) && !strings.HasSuffix(s, ".") && filepath.IsLocal(s)
}

// A relay forwards to one fixed origin, irrespective of the incoming URL.
func (cfg Config) WithGitea(origin string) Config {
	if origin != cfg.Gitea {
		cfg.Gitea, cfg.Relay, cfg.CA = origin, "", ""
	}
	return cfg
}

var hostLabel = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)

func validHost(u *url.URL) bool {
	host := u.Hostname()
	if host == "" || len(host) > 253 || strings.EqualFold(host, "github.com") || strings.EqualFold(host, "gitlab.com") || strings.HasSuffix(u.Host, ":") {
		return false
	}
	if port := u.Port(); port != "" {
		if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
			return false
		}
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		return ip.Zone() == "" && ip.Is6() == strings.HasPrefix(u.Host, "[")
	}
	if strings.ContainsAny(u.Host, "[]") || strings.Trim(host, "0123456789.") == "" {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if !hostLabel.MatchString(label) {
			return false
		}
	}
	return true
}

func (cfg Config) Check() error {
	if cfg.Gitea == "" && cfg.Relay == "" {
		return nil
	}
	u, e := url.Parse(cfg.Gitea)
	if e != nil || u.User != nil || cfg.Gitea != u.Scheme+"://"+u.Host || (u.Scheme != "https" && u.Scheme != "http") || !validHost(u) {
		return errors.New("invalid Gitea origin")
	}
	if cfg.Relay != "" {
		v, e := url.Parse(cfg.Relay)
		if e != nil || v.Hostname() != "127.0.0.1" || v.Port() == "" || cfg.Relay != "https://"+v.Host || cfg.CA == "" {
			return errors.New("expected a TLS loopback relay and CA file")
		}
	}
	return nil
}
func (cfg Config) Normalize(r *Request) error {
	if cfg.Root == "" || cfg.Check() != nil {
		return errors.New("Repository cloning is not configured.")
	}
	source := strings.TrimSpace(r.Source)
	host := cfg.Origin(source)
	path := strings.TrimPrefix(source, host+"/")
	if host == "" || !(Probe{Origin: host, Repository: path}).ValidRepository() {
		return errors.New("Use the configured repository URL with an owner and repository name.")
	}
	path = strings.TrimSuffix(path, ".git")
	name := path[strings.LastIndexByte(path, '/')+1:]
	r.Source = host + "/" + path + ".git"
	r.Folder = strings.TrimSpace(r.Folder)
	if r.Folder == "" {
		r.Folder = name
	}
	if !ValidName(r.Folder) {
		return errors.New("Choose a single folder name using letters, numbers, underscores, dots or hyphens.")
	}
	return ValidateCredentials(host, r.Username, r.Token)
}

func ValidateCredentials(host, username, token string) error {
	if len(token) > 1024 || strings.ContainsAny(token, "\x00\r\n ") || len(username) > 120 || strings.ContainsAny(username, ":\r\n\x00") {
		return errors.New("Invalid Git credentials.")
	}
	if token != "" && host != GitHub && host != GitLab && username == "" {
		return errors.New("Enter your Gitea username with the access token.")
	}
	return nil
}

const Timeout = 15 * time.Minute

var unavailable = errors.New("Git worker unavailable. Check the server and workspace before retrying.")

// Clone uses a private Unix socket for separated service identities.
func (cfg Config) Clone(r Request) error {
	if e := cfg.Normalize(&r); e != nil {
		return e
	}
	if cfg.Socket == "" {
		return cfg.local(r)
	}
	c, e := net.DialTimeout("unix", cfg.Socket, 5*time.Second)
	if e != nil {
		return unavailable
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(Timeout + 10*time.Second))
	if json.NewEncoder(c).Encode(workerRequest{Request: r, Gitea: cfg.Gitea}) != nil {
		return unavailable
	}
	var msg string
	if json.NewDecoder(io.LimitReader(c, 4096)).Decode(&msg) != nil {
		return unavailable
	}
	if msg != "" {
		return errors.New(msg)
	}
	return nil
}

// Only the private socket carries the effective origin. Public requests cannot set it.
type workerRequest struct {
	Request
	Forge     *ForgeRequest `json:"forge,omitempty"`
	Probe     *Probe        `json:"probe,omitempty"`
	Gitea     string        `json:"gitea"`
	Operation *Operation    `json:"operation,omitempty"`
}

func (cfg Config) Serve(in io.Reader, out io.Writer) error {
	var r workerRequest
	msg := "Invalid worker request."
	if json.NewDecoder(io.LimitReader(in, 2<<20)).Decode(&r) == nil {
		cfg.Socket = ""
		cfg = cfg.WithGitea(r.Gitea)
		if r.Probe != nil {
			if r.Forge != nil {
				return json.NewEncoder(out).Encode(cfg.Forge(context.Background(), *r.Probe, *r.Forge))
			}
			return json.NewEncoder(out).Encode(cfg.CheckAccess(context.Background(), *r.Probe))
		}
		if r.Operation != nil {
			r.Operation.Directory = r.Folder
			return json.NewEncoder(out).Encode(cfg.Run(*r.Operation))
		}
		if err := cfg.Clone(r.Request); err != nil {
			msg = err.Error()
		} else {
			msg = ""
		}
	}
	return json.NewEncoder(out).Encode(msg)
}
func (cfg Config) local(r Request) error {
	dest := filepath.Join(cfg.Root, r.Folder)
	if e := os.Mkdir(dest, 0750); e != nil {
		return errors.New("Cannot create folder. Check the name, free space and permissions.")
	}
	created, err := os.Lstat(dest)
	if err != nil {
		return unavailable
	}
	keep := false
	defer func() {
		if cur, e := os.Lstat(dest); !keep && e == nil && os.SameFile(created, cur) {
			_ = os.RemoveAll(dest)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), Timeout)
	defer cancel()
	args, env, relay, closeTransport, err := cfg.transport(ctx, r, false)
	if err != nil {
		return err
	}
	defer closeTransport()
	cmd := exec.CommandContext(ctx, "git", append(args, "clone", "--quiet", "--no-local", "--no-recurse-submodules", "--template=", "--", r.Source, dest)...)
	cmd.Dir = cfg.Root
	cmd.Env = env
	cmd.WaitDelay = 2 * time.Second
	if e := cmd.Run(); e != nil {
		if ctx.Err() != nil {
			return errors.New("Clone timed out. Check connectivity and repository size.")
		}
		if relay {
			return errors.New("Gitea clone failed. Check the laptop relay, LAN connection, repository and read token.")
		}
		return errors.New("Clone failed. Check the repository URL, read token, server connectivity and disk space.")
	}
	if err := (checkout{ctx, cfg, dest}).setAuthor(); err != nil {
		return err
	}
	keep = true
	return nil
}
func (cfg Config) transport(ctx context.Context, r Request, push bool) ([]string, []string, bool, func(), error) {
	args := []string{"-c", "credential.helper=", "-c", "http.followRedirects=false", "-c", "protocol.allow=never", "-c", "protocol.https.allow=always", "-c", "protocol.http.allow=always", "-c", "fetch.fsckObjects=true"}
	env := []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_TERMINAL_PROMPT=0", "GIT_LFS_SKIP_SMUDGE=1"}
	if root := os.Getenv("SystemRoot"); root != "" {
		env = append(env, "SystemRoot="+root)
	}
	relay := cfg.Relay != "" && strings.HasPrefix(r.Source, cfg.Gitea+"/")
	if r.Token != "" || relay {
		base, closeTransport, err := cfg.gitEndpoint(ctx, r, push, relay)
		if err != nil {
			return nil, nil, relay, nil, err
		}
		env = append(env, "GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=url."+base+".insteadOf", "GIT_CONFIG_VALUE_0="+r.Source)
		return args, env, relay, closeTransport, nil
	}
	return args, env, relay, func() {}, nil
}
