# AgentGate Workbench

**AgentGate runs coding agents on your own server. You work from a browser.**

- [Start on your laptop, finish on your phone](docs/workflows.md#switch-between-devices). The task keeps running when you shut down your laptop.
- [Use your own hardware](docs/workflows.md#remote-development-on-a-private-vm). Your server stores the project and runs builds and tests.
- [Choose Codex or DeepSeek](docs/workflows.md#workspaces-and-coding-agents). Connect your account and pick a model.
- [Track tasks](docs/workflows.md#tasks-and-queue). See what's queued, what's running and how each run ended.
- [Review and publish changes](docs/workflows.md#git-review-and-ci). Inspect diffs, commit selected files and check CI.

[Install on Linux](docs/linux.md#server-package) | [Try it locally](#build-and-run) | [Feature guide](docs/workflows.md)

![AgentGate - Git branches passing through two blue arches](docs/agentgate-cover.jpg)

## From laptop to phone

Ask an agent to refactor a module and run the test suite. Once the server accepts the task, you can turn off your laptop. Keep the server online. A restart interrupts active work.

On your phone, connect to the same server over SSH and sign in with the same AgentGate account. Open **Chat** to inspect changes, read the results or answer an approval request. The agent can wait for your decision.

## What runs where

AgentGate ships as one server binary with the web interface built in. You manage the accounts and keep the checkout, conversations and task history on your machine. Keep the listener private and use [SSH forwarding](docs/linux.md#installation) for remote access.

The agent runs on your server and sends requests to its model provider. These can include prompts, source code and command output. See [security and limitations](SECURITY.md).

**Personal preview.** One owner can use Codex with a ChatGPT account or [DeepSeek](docs/linux.md#deepseek-coding-worker) with a separately billed API key. [Viewers](docs/workflows.md#owner-and-viewer-access) can browse the project catalog and agent availability. AgentGate can detect Claude Code, but only Codex and DeepSeek can run tasks. See the [design prototype](docs/workflows.md#design-prototype) for ideas under exploration.

## Working with a project

- **Tasks** shows the queue, start and finish times, model and result. The server runs one coding turn at a time. You can stop a task from any signed-in owner device.
- **Git** lets you review diffs, select files to commit and push a branch. Ask the agent to [open a pull request and check CI](docs/git.md#pull-requests-and-ci-from-chat) on a configured remote.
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
2. **Connect an agent.** In **Agents**, choose **Sign in with ChatGPT** and complete the sign-in on the official OpenAI page. Your plan and limits apply. For DeepSeek, [install the worker](docs/linux.md#deepseek-coding-worker) and save your key under **Settings / Credentials**.
3. **Choose a project.** In **Workspaces**, select **Add workspace** for an existing checkout or **Clone repository** for GitHub, GitLab.com or configured Gitea. See [private repositories and saved credentials](docs/git.md#direct-connections).
4. **Send a task.** Open **Chat**, choose the agent, model and effort, and press Enter to send. Start a new conversation to switch providers. See [chat, approvals and recovery](docs/workflows.md#chat-approvals-and-recovery).

## Development

- [Design and milestones](docs/architecture.md)
- [REST contract](api/openapi.yaml)
- [OpenSpec and Workbench](openspec/README.md)
- [Contributing and checks](CONTRIBUTING.md)
- [Publishing from Gitea](docs/publication.md)
- [Security and limitations](SECURITY.md)

Gitea is the source of truth. GitHub hosts published snapshots. Development, code review and CI take place in Gitea.
