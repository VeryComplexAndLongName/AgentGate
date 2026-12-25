package editor

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
)

const runtimeDir = "/opt/agentgate/code-server"

func socket(role string) string { return "/run/agentgate-editor-" + role + ".sock" }

// Only the managed runtime and both private activation sockets enable the UI.
func Available() bool {
	for _, path := range []string{runtimeDir + "/.agentgate-managed", runtimeDir + "/bin/code-server", "/usr/bin/bwrap"} {
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || (filepath.Base(path) != ".agentgate-managed" && info.Mode().Perm()&0111 == 0) {
			return false
		}
	}
	for _, role := range []string{"owner", "developer"} {
		info, err := os.Lstat(socket(role))
		if err != nil || info.Mode()&os.ModeSocket == 0 {
			return false
		}
	}
	return true
}

type Project struct {
	Folder  string
	Trusted bool
	Agents  bool
}

type Worker struct {
	ServeAgents func(func(Prompt) Reply)
	Dial        func(context.Context) (net.Conn, error)
	Close       func()
	Done        <-chan struct{}
}

var ErrUnavailable = errors.New("The isolated editor is unavailable.")

func Start(ctx context.Context, project Project, developer bool) (*Worker, error) {
	role := "owner"
	if developer {
		role = "developer"
	}
	return start(ctx, socket(role), role, project)
}
