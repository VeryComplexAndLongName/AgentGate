# AgentGate Workbench

**Start a coding task on your laptop. Switch it off. Check progress on your phone.**

AgentGate Workbench lets you move long-running development work to a server you control. Ask an agent to refactor a module and run the test suite. Once the server accepts the task, you can close the browser or turn off your computer. Sign in to the same server with the same account on your phone to see the conversation, inspect changes, read test results or answer a request for approval.

The server must stay online. If the agent needs your decision, it can wait for you. A server restart interrupts active work.

## What can I do with AgentGate?

- **Run a long task on a private VM.** Connect over SSH and choose a frontier model available to your account. Codex or DeepSeek works on the server checkout while your computer is off. [Remote setup and diagram](docs/workflows.md#remote-development-on-a-private-vm)
- **Track every launch.** Open **Tasks** to inspect the queue, start and finish times, model, effort and result. Stop your own tasks from any signed-in device. The owner can stop any coding turn. [Tasks and queue](docs/workflows.md#tasks-and-queue)
- **Develop from a specification.** Use OpenSpec in the repository to plan and validate a change. Run OpenSpec Workbench separately for that checkout, then use AgentGate to review the code and publish the branch. [OpenSpec workflow](docs/workflows.md#develop-from-an-openspec-change)
- **Take a change through review.** Clone a GitHub, GitLab.com or Gitea repository, inspect diffs, commit selected files and push. Ask either agent to open a PR or MR, inspect CI and request a merge. [Git and review](docs/git.md#git-from-chat)
- **Manage access.** The first account created with the setup code becomes the sole administrator (**Owner**). Only the owner can manage users. Developers work in private folders with personal DeepSeek keys. Viewers can inspect the project catalog and agent availability. [Access and recovery](docs/workflows.md#owner-and-viewer-access)

**Remote access risk.** SSH forwarding requires no VPN. Check whether the provider permits use from both your location and the VM's location. Using a VM to bypass regional restrictions may violate the provider's terms. OpenAI warns that access from an unsupported country or territory may lead to account suspension or blocking. The provider may be able to identify remote operation. **The author does not recommend using a VM to bypass regional restrictions.** Use this setup at your own risk and only where permitted. [OpenAI Terms of Use](https://openai.com/policies/terms-of-use/) | [Supported countries and territories](https://help.openai.com/en/articles/7947663-chatgpt-and-openai-api-supported-countries-and-territories)

[Feature guide](docs/workflows.md) | [Linux and SSH setup](docs/linux.md) | [Security](SECURITY.md) | [Design prototype and release differences](docs/workflows.md#design-prototype)

![AgentGate - Git branches passing through two blue arches](docs/agentgate-cover.jpg)

**Private server preview.** One owner can use Codex via ChatGPT sign-in. Optional [DeepSeek setup](docs/linux.md#deepseek-coding-worker) uses a separately billed API key. Developers need the isolated Linux runtime. Viewers have read-only catalog access. Claude Code is discoverable only. Keep the listener private. See [Linux and SSH setup](docs/linux.md) and [security](SECURITY.md).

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

Open [the workbench](http://127.0.0.1:8787). Without `-root` coding is disabled. The default data location is AgentGate under the OS user configuration directory. The listener accepts only the configured loopback address and port.

1. Use the private setup-code file under the data directory once to create an owner. Choose a username and a password of at least 12 characters.
2. For Codex, open **Agents** and select **Sign in with ChatGPT**. Enter the displayed code at the official OpenAI page. Your plan and limits apply. Use the same owner login on each device.
3. In **Workspaces** select **Clone repository**. Paste a GitHub, GitLab.com or configured Gitea URL or choose a provider and enter owner/repository. Set an optional folder name. Use **Settings / Credentials** to save an account per provider for clone, pull and push. Alternatively, expand **Private repository** for a one-time token. The server registers the checkout for Codex. Use **Add workspace** for an existing directory. See [Git and LAN setup](docs/git.md).
4. Open **Chat** for the project. Choose the agent, model and effort. For DeepSeek, save your API key under **Settings / Credentials** first. Start a new conversation to switch providers. You can also sign in directly from the composer and keep your draft. If device codes are disabled, enable them under ChatGPT Settings / Security, cancel the pending code and request a new one. Press Enter to send, Shift+Enter for another line. Use the stop button to interrupt. The server runs one turn at a time and queues additional conversations.
5. On another device, sign in to the same server and open **Chat**. Select the conversation to see the result or a pending request. [What syncs across devices](docs/workflows.md#switch-between-devices). A server restart interrupts work. Check files before continuing. Forgetting a workspace deletes its AgentGate chats and leaves project files and the CLI's own history intact.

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
