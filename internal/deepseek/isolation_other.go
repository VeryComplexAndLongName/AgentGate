//go:build !linux

package deepseek

import (
	"context"
	"errors"

	"github.com/VeryComplexAndLongName/AgentGate/internal/agent"
	"github.com/VeryComplexAndLongName/AgentGate/internal/codex"
)

func IsolationAvailable() bool { return false }
func RunIsolated(context.Context, string, agent.Request, <-chan agent.Decision) error {
	return errors.New("Developer coding requires Linux isolation.")
}
func IsolatedWorker() error { return errors.New("Developer coding requires Linux isolation.") }

func CodexAvailable() bool { return false }
func RunCodex(context.Context, string, agent.Request, <-chan agent.Decision) error {
	return errors.New("Developer coding requires Linux isolation.")
}

func ConnectSubscription(string) (*codex.Client, error) { return nil, SubscriptionUnavailable }
func RunSubscription(context.Context, string, agent.Request, <-chan agent.Decision) error {
	return SubscriptionUnavailable
}
