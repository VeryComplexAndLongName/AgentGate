package deepseek

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/VeryComplexAndLongName/AgentGate/internal/agent"
	"github.com/VeryComplexAndLongName/AgentGate/internal/codex"
)

func subscriptionCommand() *exec.Cmd {
	return exec.Command(projectCLI, "app-server", "--listen", "stdio://",
		"-c", `forced_login_method="chatgpt"`,
		"-c", `model_provider="openai"`,
		"-c", `cli_auth_credentials_store="file"`,
		"-c", `web_search="disabled"`,
		"-c", "features.apps=false",
		"-c", `default_permissions="agentgate"`,
		"-c", `permissions.agentgate.extends=":workspace"`,
		"-c", `permissions.agentgate.filesystem={ "/profile/auth.json"="deny", "/profile/log"="deny", "/profile/sessions"="deny", "/profile/state_5.sqlite"="deny" }`,
		"-c", `permissions.agentgate.network.enabled=false`)
}

func ConnectSubscription(profile string) (*codex.Client, error) {
	if !CodexAvailable() || os.MkdirAll(profile, 0700) != nil {
		return nil, SubscriptionUnavailable
	}
	if resolved, err := filepath.EvalSymlinks(profile); err != nil || resolved != profile {
		return nil, SubscriptionUnavailable
	}
	cmd := subscriptionCommand()
	cmd.Dir = profile
	cmd.Env = []string{"HOME=" + profile, "CODEX_HOME=" + profile, "PATH=/usr/bin:/bin", "SHELL=/bin/bash"}
	return codex.ConnectCommand(cmd)
}

func RunSubscription(ctx context.Context, profile string, r agent.Request, decisions <-chan agent.Decision) error {
	if resolved, err := filepath.EvalSymlinks(profile); err != nil || resolved != profile {
		return SubscriptionUnavailable
	}
	return isolated(ctx, "", r, decisions, true, profile)
}
