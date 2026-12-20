// Package agent defines the shared boundary between provider adapters and chat.
package agent

type Request struct {
	Remote, Folder, Prompt, Model, Effort string
	GitURL                                string
	Preview                               func(fragment string)
	FileDiff                              func(path string) string
	SaveThread                            func(string) error
	Event                                 func(kind, body string) error
	Pending                               func(*Approval)
}
type Approval struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Detail string `json:"detail"`
}
type Decision struct {
	ID     string
	Accept bool
	Answer string
}

const GitInstructions = "For operations on configured GitHub or Gitea remotes use the AgentGate workspace_git tool with a remote name. Use check for access or dry runs. Only request pull or push when the user asks for it. Never request, print or look for credentials. Do not retry denied operations through the shell."
