# AgentGate Workbench

![AgentGate - Git branches passing through two blue arches](docs/agentgate-cover.jpg)

Use your browser to work on repositories stored on a personal development server. Chat with Codex or DeepSeek, select a model and reasoning effort, inspect commands and diffs, respond to approval requests and return to long tasks from another device.

**Personal preview.** One owner can use Codex via ChatGPT sign-in. Optional [DeepSeek setup](docs/linux.md#deepseek-coding-worker) uses a separately billed API key. Viewers have read-only catalog access. Claude Code is discoverable only. Keep the listener private. See [Linux and SSH setup](docs/linux.md) and [security](SECURITY.md).

## Build and run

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

Open [the workbench](http://127.0.0.1:8787). Without `-root` coding is disabled. The default data location is AgentGate under the OS user configuration directory. The listener accepts only the configured loopback address and port.

1. Use the private setup-code file under the data directory once to create an owner. Choose a username and a password of at least 12 characters.
2. For Codex, open **Agents** and select **Sign in with ChatGPT**. Enter the displayed code at the official OpenAI page. Your plan and limits apply. Use the same owner login on each device.
3. In **Workspaces** select **Clone repository**. Paste a GitHub, GitLab.com or configured Gitea URL or choose a provider and enter owner/repository. Set an optional folder name. Use **Settings / Credentials** to save an account per provider for clone, pull and push. Alternatively, expand **Private repository** for a one-time token. The server registers the checkout for Codex. Use **Add workspace** for an existing directory. See [Git and LAN setup](docs/git.md).
4. Open **Chat** for the project. Choose the agent, model and effort. For DeepSeek, save your API key under **Settings / Credentials** first. Start a new conversation to switch providers. You can also sign in directly from the composer and keep your draft. If device codes are disabled, enable them under ChatGPT Settings / Security, cancel the pending code and request a new one. Press Enter to send, Shift+Enter for another line. Use the stop button to interrupt. Only one turn runs at a time.
5. You can close the laptop. Select the conversation on return to see the result or a pending request. A server restart interrupts work. Check files before continuing. Forgetting a workspace deletes its AgentGate chats and leaves project files and the CLI's own history intact.

## Git from the browser

Choose **Git** beside a workspace or in the chat header after the agent stops. Inspect file diffs, choose whole files and enter the author name, email and commit message. **Branches** creates or switches local branches. **Sync** lets you select or add a remote and pull or push the current branch. Confirm the destination before sending any commits. See [Git access and limitations](docs/git.md).

## Development

- [Design and milestones](docs/architecture.md)
- [REST contract](api/openapi.yaml)
- [OpenSpec and Workbench](openspec/README.md)
- [Contributing and checks](CONTRIBUTING.md)
- [Publishing from Gitea](docs/publication.md)
- [Security and limitations](SECURITY.md)

Gitea is the source of truth. GitHub hosts published snapshots. Development, code review and CI take place in Gitea.

## Agent activity and Git

Codex and DeepSeek share the chat transcript. Inspect commands, results, plans, file changes and diffs as they arrive. Open a row for the full recorded detail. DeepSeek shows a temporary writing preview while its ACP session prepares the saved message.

With **Use automatically** enabled in Git settings, ask either agent to check a named remote, pull or push through `workspace_git`. Review the target and revision before approving. See [managed transfers](docs/git.md#git-from-chat).
