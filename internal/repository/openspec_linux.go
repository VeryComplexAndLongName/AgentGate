package repository

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Run only the installed, administrator-managed CLI. The isolated namespace
// has no host network, credentials, worker home or sibling projects.
func (g checkout) workbench(op Operation) Result {
	result := g.inspectProject()
	p := result.Project
	action := strings.TrimPrefix(op.Action, "openspec-")
	if action == "status" {
		return result
	}
	if !op.Confirm {
		return failure("Confirm the project operation first.")
	}
	tools := WorkbenchTools()
	if !tools["OpenSpec CLI"] || !tools["Workbench CLI"] || !tools["Node.js"] || !tools["Bubblewrap"] {
		return failure("Install the isolated Workbench runtime first.")
	}
	if action == "init" && p.State != "missing" || action != "init" && p.State != "ready" {
		return failure("Project state changed. Check the workspace again.")
	}
	bin := runtimeRoot + "openspec"
	args := []string{"validate", "--all", "--strict"}
	mount := "--ro-bind"
	switch action {
	case "init":
		args = []string{"init", "--tools", "none", "--language", "en", "--no-animation"}
		mount = "--bind"
	case "new":
		if !regexp.MustCompile(`^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`).MatchString(op.Name) || !ValidName(op.Name) || op.Name == "archive" {
			return failure("Choose a lowercase change name with hyphens.")
		}
		if _, err := os.Lstat(filepath.Join(g.path, "openspec", "changes", op.Name)); !os.IsNotExist(err) {
			return failure("This change already exists.")
		}
		args = []string{"new", "change", op.Name, "--schema", "spec-driven"}
	case "validate":
	case "diagnose":
		bin = runtimeRoot + "openspec-ui-cli"
		args = []string{"diagnose", "workspace", "--cwd", "/project"}
	case "prepare":
		bin = runtimeRoot + "openspec-ui-cli"
		args = []string{"show", "stages", "--cwd", "/project"}
	default:
		return failure("Unknown project operation.")
	}
	flags := []string{"--unshare-all", "--new-session", "--die-with-parent", "--cap-drop", "ALL", "--clearenv",
		"--ro-bind", "/usr", "/usr", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64",
		"--ro-bind", "/opt/agentgate/node", "/opt/agentgate/node", "--ro-bind", "/opt/agentgate/workbench", "/opt/agentgate/workbench",
		mount, g.path, "/project", "--dev", "/dev", "--proc", "/proc", "--tmpfs", "/tmp", "--dir", "/home", "--chdir", "/project",
		"--setenv", "PATH", "/opt/agentgate/node/bin:" + runtimeRoot + ":/usr/bin", "--setenv", "HOME", "/home", "--setenv", "NO_COLOR", "1", "--setenv", "OPENSPEC_TELEMETRY", "0", bin}
	if action == "new" {
		flags = append(flags[:len(flags)-1], "--bind", filepath.Join(g.path, "openspec", "changes"), "/project/openspec/changes", bin)
	}
	if action == "diagnose" {
		flags = append(flags[:len(flags)-1], planAdapters(op.CodexReady, op.DeepSeekReady)...)
		flags = append(flags, "--setenv", "PATH", "/agents:/opt/agentgate/node/bin:"+runtimeRoot+":/usr/bin", bin)
	}
	cmd := exec.CommandContext(g.ctx, "/usr/bin/bwrap", append(flags, args...)...)
	var output limited
	cmd.Stdout = &output
	cmd.Stderr = &output
	cmd.WaitDelay = time.Second
	err := cmd.Run()
	if output.overflow {
		return failure("Workbench output exceeded the limit.")
	}
	if err != nil {
		if output.data.Len() > 0 && action != "init" {
			result.Error = "Workbench check failed."
			result.Notice = strings.TrimSpace(output.data.String())
			return result
		}
		return failure("Workbench check failed. Review the project configuration and isolated runtime.")
	}
	result = g.inspectProject()
	if result.Project.State != "ready" {
		return failure("OpenSpec did not create the expected project directories.")
	}
	result.Notice = strings.TrimSpace(output.data.String())
	return result
}
