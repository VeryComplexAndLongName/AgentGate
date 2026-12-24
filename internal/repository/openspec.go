package repository

import (
	"os"
	"path/filepath"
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

type ProjectCheck struct {
	State   string   `json:"state"`
	Changes []string `json:"changes"`
	Harness bool     `json:"harness"`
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
	if info, err = os.Lstat(filepath.Join(g.path, "agent-harness.json")); err == nil {
		if !info.Mode().IsRegular() {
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
		}
	}
	sort.Strings(check.Changes)
	check.State = "ready"
	return result
}
