# AgentGate Workbench

**AgentGate runs coding agents on your own server. You work from a browser.**

![AgentGate Workspace showing a Codex conversation and a task list with queued, running and completed tasks](docs/workspace-chat-tasks.png)

*Sample data. Codex reports the test results for task #20 while task #21 runs and a DeepSeek request waits in the queue.*

- [Start on your laptop, finish on your phone](docs/workflows.md#switch-between-devices). Your server keeps working after you shut down your laptop.
- [Use your own infrastructure](docs/workflows.md#remote-development-on-a-private-vm). Your server stores the project and runs builds and tests.
- [Choose Codex or DeepSeek](docs/workflows.md#workspaces-and-coding-agents). Use your own ChatGPT account for Codex or the shared DeepSeek connection.
- [Track tasks](docs/workflows.md#tasks-and-queue). See what's queued, what's running and how each run ended.
- [Review and publish changes](docs/workflows.md#git-review-and-ci). Inspect diffs, commit selected files and check CI.

[Install on Linux](docs/linux.md#server-package) | [Try it locally](#build-and-run) | [Feature guide](docs/workflows.md) | [Articles](https://openspec-ui.dev/articles/?product=agentgate)

## From laptop to phone

Ask an agent to refactor a module and run the test suite. Once the server accepts the task, you can turn off your laptop. Keep the server online. A restart interrupts active work.

On your phone, connect to the same server over SSH and sign in with the same AgentGate account. Open **Conversations** in the Workspace chat panel to inspect changes, read the results or answer an approval request. The agent can wait for your decision.

## What runs where

AgentGate ships as one server binary with the web interface built in. You manage the accounts and keep the checkout, conversations and task history on your machine. Keep the listener private and use [SSH forwarding](docs/linux.md#installation) for remote access.

The agent runs on your server and sends requests to its model provider. These can include prompts, source code and command output. See [security and limitations](SECURITY.md).

## Who can use it

This private server preview has three [roles](docs/workflows.md#owner-and-viewer-access).

- **Owner** manages users, connects Codex with ChatGPT or [DeepSeek](docs/linux.md#deepseek-coding-worker) with a separately billed API key, and can stop any coding task.
- **Developer** works in a private project folder with the shared DeepSeek connection or a personal ChatGPT login for Codex. This role requires the [isolated Linux runtime](docs/linux.md#deepseek-coding-worker). The owner can read conversations. Only the person who started a conversation can continue it or approve requests.
- **Viewer** can browse the owner's project catalog and see which agents are available.

AgentGate can detect Claude Code. Coding tasks use Codex or DeepSeek. The [design prototype](docs/workflows.md#design-prototype) explores additional features.

## Working with a project

- **Workspace** links the counts for workspaces, active tasks and available agents to their lists.
- **Chat** remembers your last agent and each agent's model and reasoning effort across web chat and VS Code. [See how new chats choose a connection](docs/workflows.md#chat-approvals-and-recovery).
- **Tasks** shows the queue, start and finish times, model and result. The server runs one coding turn at a time and rotates between accounts with work waiting. You can stop your own tasks from any signed-in device.
- **Git** lets the owner review diffs, select files to commit and push a branch. Ask the agent to [open a pull request and check CI](docs/git.md#pull-requests-and-ci-from-chat) on a configured remote.
- **VS Code** is optional. [Install code-server on the Linux host](docs/linux.md#optional-vs-code-editor) to open an authorized workspace in a separate, isolated tab. Choose **Open in VS Code with agents** to chat in the bundled AgentGate extension.
- **OpenSpec** is optional. [Plan a change in OpenSpec Workbench](docs/workflows.md#develop-from-an-openspec-change), then use AgentGate to implement it in the same checkout.

## Remote access and provider rules

**Remote access risk.** SSH forwarding requires no VPN. Check whether the provider permits use from both your location and the VM's location. Using a VM to bypass regional restrictions may violate the provider's terms. OpenAI warns that access from an unsupported country or territory may lead to account suspension or blocking. The provider may be able to identify remote operation. **The author does not recommend using a VM to bypass regional restrictions.** Use this setup at your own risk and only where permitted. [OpenAI Terms of Use](https://openai.com/policies/terms-of-use/) | [Supported countries and territories](https://help.openai.com/en/articles/7947663-chatgpt-and-openai-api-supported-countries-and-territories)

## Build and run

For a new Linux amd64 VM, see [the server package](docs/linux.md#server-package). The application header shows the responding server version and build.

Install Go 1.27.5 and Node.js 24.21 with npm. From the repository root run

```sh
npm ci
npm run check
```

The binary includes the web client. Use a private data directory outside your projects. For local trials use a dedicated OS account with the official Codex CLI on PATH. Start the server from a trusted directory. For example on Linux:

```sh
mkdir -p "$HOME/projects" "$HOME/.local/share/agentgate"
chmod 700 "$HOME/.local/share/agentgate"
./bin/agentgate -root "$HOME/projects" -data "$HOME/.local/share/agentgate"
```

Open [AgentGate](http://127.0.0.1:8787). The listener accepts connections only on the configured loopback address and port. Without `-root`, coding is disabled. If you omit `-data`, AgentGate uses the OS user configuration directory.

1. **Create the owner.** Use the private setup-code file in the data directory once. Choose a username and a password of at least 12 characters.
2. **Connect an agent.** In **Agents**, choose **Sign in with ChatGPT** and complete the sign-in on the official OpenAI page. Your plan and limits apply. For DeepSeek, [install the worker](docs/linux.md#deepseek-coding-worker) and save the shared key under **Settings / Credentials** as owner.
3. **Choose a project.** In **Workspaces**, select **Add workspace** for an existing checkout or **Clone repository** for GitHub, GitLab.com or configured Gitea. See [private repositories and saved credentials](docs/git.md#direct-connections).
4. **Send a task.** Select **Use in chat** beside the checkout, choose the agent, model and effort, and press Enter to send. Start a new conversation to switch providers. See [chat, approvals and recovery](docs/workflows.md#chat-approvals-and-recovery).

## Development

- [Design and milestones](docs/architecture.md)
- [REST contract](api/openapi.yaml)
- [OpenSpec and Workbench](openspec/README.md)
- [Contributing and checks](CONTRIBUTING.md)
- [Publishing from Gitea](docs/publication.md)
- [Security and limitations](SECURITY.md)

Gitea is the source of truth. GitHub hosts published snapshots. Development, code review and CI take place in Gitea.
