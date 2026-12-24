package repository

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func verifyPackage(ctx context.Context, temp, pkg string, files map[string]string) *TestReport {
	report := &TestReport{Package: pkg, Status: "failed"}
	started := time.Now()
	defer func() { report.DurationMS = time.Since(started).Milliseconds() }()
	if pkg == "" {
		report.Status = "inspection"
		return report
	}
	dir := filepath.Join(temp, "tests")
	if os.MkdirAll(filepath.Join(dir, pkg), 0700) != nil {
		report.Output = "Cannot prepare the test sandbox."
		return report
	}
	for name, data := range files {
		if name != "go.mod" && name != "go.sum" && (!strings.HasSuffix(name, ".go") || filepath.ToSlash(filepath.Dir(name)) != pkg) {
			continue
		}
		if os.WriteFile(filepath.Join(dir, name), []byte(data), 0600) != nil {
			report.Output = "Cannot prepare the test snapshot."
			return report
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	args := []string{
		"--unshare-all", "--new-session", "--die-with-parent", "--cap-drop", "ALL", "--clearenv", "--ro-bind", "/usr", "/usr", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64", "--ro-bind", "/opt/agentgate/go", "/opt/agentgate/go", "--dev", "/dev", "--proc", "/proc",
		"--setenv", "PATH", "/opt/agentgate/go/bin:/usr/bin",
		"--setenv", "HOME", "/tmp",
		"--setenv", "GOCACHE", "/tmp/cache",
		"--setenv", "GOPROXY", "off",
		"--setenv", "GOTOOLCHAIN", "local",
		"--setenv", "GOWORK", "off",
		"--setenv", "CGO_ENABLED", "0",
		"--setenv", "GOMAXPROCS", "1",
		"--setenv", "GOMEMLIMIT", "170MiB",
		"--setenv", "GOENV", "off",
		"--setenv", "GOFLAGS", "-p=1",
		"--setenv", "GIT_CONFIG_NOSYSTEM", "1",
		"--ro-bind", dir, "/project", "--tmpfs", "/tmp", "--chdir", "/project",
		"/opt/agentgate/go/bin/go", "test", "-mod=readonly", "-count=1", "-v", "-timeout=30s", "./" + pkg}
	cmd := exec.CommandContext(ctx, "/usr/bin/bwrap", args...)
	cmd.WaitDelay = time.Second
	var output limited
	cmd.Stdout, cmd.Stderr = &output, &output
	err := cmd.Run()
	report.Output = strings.TrimSpace(output.data.String())
	switch {
	case ctx.Err() != nil:
		report.Output += "\nTest run interrupted or timed out."
	case output.overflow:
		report.Output += "\nTest output exceeded 512 KiB."
	case err != nil:
		if report.Output == "" {
			report.Output = err.Error()
		}
		report.Output += "\nCheck the Go toolchain, offline dependencies and test errors."
	case !strings.Contains("\n"+report.Output, "\n--- PASS: "):
		report.Output += "\nNo passing tests found."
	default:
		report.Status = "passed"
	}
	return report
}
