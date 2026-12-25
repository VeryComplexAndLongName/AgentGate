package editor

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// The control connection stays open for the life of the systemd instance.
// Pin the socket inode rather than resolving a path writable by the sandbox
// on every HTTP and WebSocket connection.
func start(ctx context.Context, activation, role string, project Project) (*Worker, error) {
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", activation)
	if err != nil {
		return nil, err
	}
	defer func() {
		if conn != nil {
			conn.Close()
		}
	}()
	conn.SetDeadline(time.Now().Add(20 * time.Second))
	if err = json.NewEncoder(conn).Encode(project); err != nil {
		return nil, err
	}
	path, err := bufio.NewReader(io.LimitReader(conn, 256)).ReadString('\n')
	path = strings.TrimSuffix(path, "\n")
	if err != nil || filepath.Dir(path) != "/run" || !strings.HasPrefix(filepath.Base(path), "agentgate-editor-"+role+"-") {
		return nil, ErrUnavailable
	}
	const openPath = 0x200000 // Linux O_PATH
	fd, err := syscall.Open(filepath.Join(path, "editor.sock"), openPath|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(fd), "editor.sock")
	info, err := file.Stat()
	if err != nil || info.Mode()&os.ModeSocket == 0 {
		file.Close()
		return nil, ErrUnavailable
	}
	control := conn
	conn = nil
	control.SetDeadline(time.Time{})
	done := make(chan struct{})
	worker := &Worker{
		Done: done,
		Dial: func(ctx context.Context) (net.Conn, error) {
			var result net.Conn
			raw, e := file.SyscallConn()
			if e != nil {
				return nil, e
			}
			if err := raw.Control(func(fd uintptr) {
				result, e = (&net.Dialer{}).DialContext(ctx, "unix", fmt.Sprintf("/proc/self/fd/%d", fd))
			}); err != nil {
				return nil, err
			}
			return result, e
		},
		Close: func() { file.Close(); control.Close() },
	}
	if project.Agents {
		worker.ServeAgents = func(handle func(Prompt) Reply) {
			defer close(done)
			input := json.NewDecoder(control)
			output := json.NewEncoder(control)
			for {
				var request Prompt
				if input.Decode(&request) != nil || output.Encode(handle(request)) != nil {
					return
				}
			}
		}
	} else {
		go func() { io.Copy(io.Discard, control); close(done) }()
	}
	return worker, nil
}

// Run is invoked only by a private, per-connection systemd unit.
func Run(role, root string) error {
	if role != "owner" && role != "developer" {
		return ErrUnavailable
	}
	var project Project
	if json.NewDecoder(io.LimitReader(os.Stdin, 8192)).Decode(&project) != nil {
		return ErrUnavailable
	}
	return run(role, root, project, os.Getenv("RUNTIME_DIRECTORY"), runtimeDir, os.Stdin, os.Stdout)
}

func run(role, root string, selected Project, bridge, runtime string, control io.Reader, ready io.Writer) error {
	folder := selected.Folder
	rel, err := filepath.Rel(root, folder)
	if err != nil || !filepath.IsAbs(root) || rel == "." || !filepath.IsLocal(rel) || !filepath.IsAbs(bridge) {
		return ErrUnavailable
	}
	if resolved, err := filepath.EvalSymlinks(folder); err != nil || resolved != folder {
		return ErrUnavailable
	}
	base, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer base.Close()
	project, err := base.Open(rel)
	if err != nil {
		return err
	}
	defer project.Close()
	if info, err := project.Stat(); err != nil || !info.IsDir() {
		return ErrUnavailable
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	disconnected := make(chan struct{})
	if !selected.Agents {
		go func() { io.Copy(io.Discard, control); close(disconnected); cancel() }()
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	socket, closeProxy, err := providerSocket(ctx, role)
	if err != nil {
		return err
	}
	defer closeProxy()
	cmd := exec.CommandContext(ctx, "/usr/bin/bwrap",
		"--unshare-all", "--unshare-user", "--die-with-parent", "--new-session", "--cap-drop", "ALL", "--clearenv",
		"--ro-bind", "/usr", "/usr", "--symlink", "usr/bin", "/bin", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64",
		"--ro-bind", runtime, "/editor", "--bind-fd", "3", "/project", "--bind", bridge, "/bridge",
		"--dev", "/dev", "--proc", "/proc", "--tmpfs", "/tmp", "--tmpfs", "/home", "--chdir", "/project",
		"--setenv", "PATH", "/usr/bin:/bin", "--setenv", "HOME", "/home", "--setenv", "SHELL", "/bin/bash",
		"--setenv", "LANG", "C.UTF-8", "--setenv", "USER", "editor",
		"--ro-bind", exe, "/agentgate",
		"--ro-bind", socket, "/provider.sock",
		"--ro-bind", "/etc/ssl/certs/ca-certificates.crt", "/etc/ssl/certs/ca-certificates.crt",
		"/agentgate", "-editor-bridge", "--", "/editor/bin/code-server", "--socket", "/bridge/editor.sock", "--socket-mode", "0660", "--auth", "none",
		"--disable-proxy", "--disable-telemetry", "--disable-update-check", "--disable-file-cache", "--enable-remote-storage",
		"--idle-timeout-seconds", "1200", "--user-data-dir", "/home/data", "--extensions-dir", "/home/extensions", "/project")
	if selected.Agents {
		if !selected.Trusted {
			return ErrUnavailable
		}
		name, stop, err := agentSocket(ctx, cancel, control, ready, role)
		if err != nil {
			return err
		}
		defer stop()
		cmd.Args = append([]string{cmd.Args[0], "--ro-bind", name, "/agents.sock"}, cmd.Args[1:]...)
	}
	if selected.Trusted {
		cmd.Args = append(cmd.Args, "--disable-workspace-trust")
	}
	cmd.ExtraFiles = []*os.File{project}
	cmd.Stderr = os.Stderr
	if err = cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() {
		err := cmd.Wait()
		select {
		case <-disconnected:
			done <- nil
		default:
			done <- err
		}
	}()
	timeout := time.NewTimer(15 * time.Second)
	defer timeout.Stop()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case err := <-done:
			return err
		case <-timeout.C:
			cancel()
			<-done
			return ErrUnavailable
		case <-tick.C:
			conn, err := net.DialTimeout("unix", filepath.Join(bridge, "editor.sock"), time.Second)
			if err != nil {
				continue
			}
			conn.Close()
			if _, err = fmt.Fprintln(ready, bridge); err != nil {
				cancel()
			}
			return <-done
		}
	}
}
