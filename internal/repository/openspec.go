package repository

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const runtimeRoot = "/opt/agentgate/workbench/node_modules/.bin/"

func WorkbenchTools() map[string]bool {
	tools := map[string]bool{}
	for name, path := range map[string]string{
		"OpenSpec CLI": runtimeRoot + "openspec", "Workbench CLI": runtimeRoot + "openspec-ui-cli",
		"Node.js": "/opt/agentgate/node/bin/node", "npm": "/opt/agentgate/node/bin/npm", "Git": "/usr/bin/git", "Bubblewrap": "/usr/bin/bwrap",
		"Codex": "/opt/agentgate/codex/bin-root/bin/codex", "DeepSeek": "/opt/agentgate/deepseek/node_modules/.bin/dsh",
	} {
		info, err := os.Stat(path)
		tools[name] = err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0
	}
	return tools
}

type PlanAgent func(context.Context, string) (string, error)

type Progress struct {
	Done  int    `json:"done"`
	Total int    `json:"total"`
	Title string `json:"title"`
}
type ProjectCheck struct {
	Progress map[string]Progress `json:"progress,omitempty"`
	State    string              `json:"state"`
	Changes  []string            `json:"changes"`
	Agents   []string            `json:"agents,omitempty"`
	Author   string              `json:"author,omitempty"`
	Harness  bool                `json:"harness"`
}

var taskLine = regexp.MustCompile(`(?m)^\s*[-*] \[([ xX])\] `)

func changeProgress(path string) Progress {
	root, err := os.OpenRoot(path)
	if err != nil {
		return Progress{}
	}
	defer root.Close()
	read := func(name string) string {
		info, err := root.Lstat(name)
		if err != nil || !info.Mode().IsRegular() {
			return ""
		}
		f, err := root.Open(name)
		if err != nil {
			return ""
		}
		defer f.Close()
		data, _ := io.ReadAll(io.LimitReader(f, 128<<10))
		return string(data)
	}
	var p Progress
	for _, match := range taskLine.FindAllStringSubmatch(read("tasks.md"), -1) {
		p.Total++
		if match[1] != " " {
			p.Done++
		}
	}
	for _, line := range strings.Split(read("proposal.md"), "\n") {
		if strings.HasPrefix(line, "# ") {
			p.Title = strings.TrimSpace(line[2:])
			break
		}
	}
	return p
}

func (g checkout) setAuthor() error {
	for _, entry := range [][2]string{{"user.name", "AgentGate Workbench"}, {"user.email", "agentgate@localhost"}} {
		if _, err := g.git("config", "--local", "--get", entry[0]); err == nil {
			continue
		} else {
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 {
				return errors.New("Cannot inspect the local Git author.")
			}
		}
		if _, err := g.git("config", "--local", entry[0], entry[1]); err != nil {
			return errors.New("Cannot configure the local Git author.")
		}
	}
	return nil
}

// Only examine direct children of the verified checkout. Never execute a
// project script or follow links to a sibling project or private data.
func (g checkout) inspectProject() Result {
	check := ProjectCheck{State: "missing", Changes: []string{}}
	result := Result{Project: &check}
	root := filepath.Join(g.path, "openspec")
	info, err := os.Lstat(root)
	if os.IsNotExist(err) {
		return result
	}
	check.State = "invalid"
	if err != nil || !info.IsDir() {
		return result
	}
	for _, name := range []string{"specs", "changes"} {
		info, err = os.Lstat(filepath.Join(root, name))
		if err != nil || !info.IsDir() {
			return result
		}
	}
	for _, dir := range []string{root, g.path} {
		info, err = os.Lstat(filepath.Join(dir, "agent-harness.json"))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || !info.Mode().IsRegular() {
			return result
		}
		check.Harness = true
	}
	entries, err := os.ReadDir(filepath.Join(root, "changes"))
	if err != nil {
		return result
	}
	for _, entry := range entries {
		if entry.IsDir() && entry.Name() != "archive" && !strings.HasPrefix(entry.Name(), ".") && ValidName(entry.Name()) {
			check.Changes = append(check.Changes, entry.Name())
			if check.Progress == nil {
				check.Progress = map[string]Progress{}
			}
			check.Progress[entry.Name()] = changeProgress(filepath.Join(root, "changes", entry.Name()))
		}
	}
	sort.Strings(check.Changes)
	name, err := g.git("config", "--local", "--get", "user.name")
	email, mailErr := g.git("config", "--local", "--get", "user.email")
	if err == nil && mailErr == nil && strings.TrimSpace(name) != "" && strings.Contains(email, "@") {
		check.Author = strings.TrimSpace(name) + " <" + strings.TrimSpace(email) + ">"
	}
	check.State = "ready"
	return result
}
