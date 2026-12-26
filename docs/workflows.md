# AgentGate feature guide

AgentGate keeps development work running on your server when your computer is off. Start with [use cases and installation](../README.md). For the layout and operational limits, see [Design prototype](#design-prototype).

- [Remote development on a private VM](#remote-development-on-a-private-vm)
- [Switch between devices](#switch-between-devices)
- [Owner and viewer access](#owner-and-viewer-access)
- [Workspaces and coding agents](#workspaces-and-coding-agents)
- [Chat, approvals and recovery](#chat-approvals-and-recovery)
- [Tasks and queue](#tasks-and-queue)
- [Develop from an OpenSpec change](#develop-from-an-openspec-change)
- [Git, review and CI](#git-review-and-ci)
- [Operations and reference](#operations-and-reference)

## Remote development on a private VM

Use a dedicated VM where your provider permits the service. Check the rules for the person using the account, the account itself and the server. With authorized access, you can work from a browser on a laptop without a VPN. The SSH tunnel carries the AgentGate UI and API traffic. The VM runs the tools and holds the project.

```text
Laptop or phone                   Private development VM
Browser                           AgentGate Server
127.0.0.1:8787  -- SSH tunnel --> 127.0.0.1:8787
                                  |
                                  +-- SQLite / chats and catalog
                                  |
                                  +-- Coding worker / project checkout
                                  |     +-- Codex -------> OpenAI
                                  |     +-- DeepSeek ----> DeepSeek API
                                  |
                                  +-- Git worker -------> GitHub
                                  |                    -> GitLab.com
                                  |                    -> Gitea
                                  |
                                  +-- Same checkout, separate tools
                                        OpenSpec CLI / OpenSpec Workbench
```

1. Follow the [Linux installation](linux.md#installation) for the web service and separate worker identities. Keep the listener private, verify the SSH host key and forward the same loopback port on each device.
2. Enroll the owner, configure the coding agent and register a trusted checkout. Start with a disposable project and check the results before granting write access.
3. Wait until the conversation shows that the server accepted the turn. You can then turn off your computer. Reconnect through SSH and sign in to the same server to resume. For a Gitea host reachable only from the laptop, see the [optional relay](git.md#optional-lan-relay). That laptop must stay online during relayed transfers.

### Provider restrictions and risk

**Use remote access at your own risk and only where permitted.** A VM in a supported country does not establish that the operator is eligible. OpenAI's terms prohibit circumventing service restrictions and impose trade controls. Using a VM to bypass a regional restriction may violate those terms. Accessing or offering access from an unsupported location can lead to blocking or suspension. Accepting the risk does not grant permission. Check the applicable terms for each provider before connecting. [OpenAI Terms of Use](https://openai.com/policies/terms-of-use/) | [Supported countries and territories](https://help.openai.com/en/articles/7947663-chatgpt-and-openai-api-supported-countries-and-territories)

The worker sees the checkout, its environment and the instructions supplied by AgentGate. Model requests normally leave from the VM. The provider can still receive account, device, network and usage information, including during sign-in on another device. Prompts and project content may also reveal how the work is being done. AgentGate offers no guarantee that a provider or agent cannot identify remote operation. [OpenAI privacy policy](https://openai.com/policies/privacy-policy/) | [AgentGate security](../SECURITY.md)

## Switch between devices

1. On your computer, send a task and wait for the conversation to show that it has started. Note the project and conversation title.
2. On your phone, use a trusted SSH client that supports local forwarding. Configure a separate key for the phone and forward local `127.0.0.1:8787` to `127.0.0.1:8787` on the same VM. Keep the tunnel open while using the browser. See [Linux and SSH setup](linux.md#installation).
3. Open [AgentGate on loopback](http://127.0.0.1:8787) and sign in with the same AgentGate owner credentials. In **Workspace**, select **Conversations** in the chat panel and reopen the conversation. You can check progress, respond to a pending request or stop the active task. A decision made on one device applies to all sessions. The server rejects a second answer to the same request.

| What you see | Where it lives |
| --- | --- |
| Registered workspaces, user accounts, sent messages, replies, recorded activity and conversation status | On the server. These survive a browser disconnect. Each authorized device reads the same records. |
| Current response preview, unresolved approvals and current or last clone job | In the running service. A restart clears temporary state and marks unfinished turns interrupted. |
| Unsent drafts, theme, open screen and scroll position | In the current browser. Send a message before switching devices if you need it in the shared history. |

Visible pages refresh periodically. Allow a few seconds for another device's changes to appear. Each browser has its own login session. Signing out on one device leaves the others connected. Changing the password revokes all sessions for that account. Drafts are stored in the browser tab session by user and conversation or new workspace. They survive a reload in that tab and are cleared on submission.

## Owner and viewer access

The first account created with the private, single-use setup code becomes the sole administrator (**Owner**). Only the owner can create and manage other accounts. Choose a unique password of at least 12 characters. Sessions expire after seven days. Use the header to change your password, sign out or switch between light and dark themes.

In **Users**, choose **Viewer** (default) or **Developer**. The owner can change roles, reset passwords and disable or restore access. These changes revoke existing sessions. Stop a user's active and queued turns before disabling the account or changing its role. Disable accounts with retained workspaces or tasks to preserve their history.

- **Viewer** can see the owner's workspace catalog and agent availability.
- **Developer** opens **Workspaces / Add workspace**, enters a folder name and uses the DeepSeek connection configured by the owner. For Codex, sign in with your own ChatGPT account under **Agents**. Choose **Use in chat** beside the workspace and select an available agent. Each account sees only its own projects, conversations and tasks. A second device signed in to the same account sees the same history.
- **Owner** can read every conversation and stop any coding turn. Only the initiating user can continue a conversation or approve its requests. Only the owner can clone repositories through AgentGate, manage Git credentials or choose the paid OpenAI project connection.

Developers need the [isolated Linux runtime](linux.md#deepseek-coding-worker). [Access requirements](../openspec/specs/operator-access/spec.md)

## Workspaces and coding agents

- **Add workspace** registers an existing absolute directory with a preferred agent. A directory can be registered once. Register the checkout inside the configured project root. Both coding agents can use it.
- **Clone repository** creates a fresh directory under the root and registers it for Codex. Use a clean URL or a provider and repository path. See [private repositories, one-time tokens and clone limits](git.md#direct-connections).
- **Forget** removes the registration and its AgentGate chats. Project files and separate CLI history remain. Back up any conversation you need before removing the registration.

| Agent | Setup | What the status means |
| --- | --- | --- |
| Codex | In **Agents**, choose **Sign in with ChatGPT**. Complete the device flow on the official page. You can also sign in from the composer and keep your draft. | Available models and effort levels depend on your account. New Codex chats use ChatGPT by default. The owner can select a configured project key before the first message. Disconnect ChatGPT in **Agents** to sign out on the server. |
| DeepSeek | Install the [ACP worker](linux.md#deepseek-coding-worker) and save the shared key under **Settings / Credentials** as owner. | A saved key indicates local configuration. The provider can still reject it when you send a message. Replace it in Settings if needed. Usage is billed separately. |
| Claude Code | Check **Agents** for CLI discovery or select it as a workspace preference. | The current release supports discovery and registration only. |

For a missing or unreadable DeepSeek key, check the worker and the server encryption key. Only the owner can manage the shared DeepSeek key. Copying it requires password confirmation. See [credential handling](../SECURITY.md). Keep credentials out of prompts and project files.

## Chat, approvals and recovery

**New chats.** On your first visit, AgentGate selects DeepSeek when available. After that, choosing an agent in either the web composer or the [VS Code panel](linux.md#optional-vs-code-editor) sets the default for your next new chat on this server. Each account remembers a separate model and reasoning effort for each agent across projects. If a choice becomes unavailable, the composer uses a supported default.

**Example.** Choose DeepSeek V4 Pro with high effort in the browser. In VS Code, start a new chat and select Codex. Your next new web chat opens with Codex. Switch back to DeepSeek to restore V4 Pro and high effort. A saved conversation keeps its original agent and connection. Changing the model or effort for a new message also updates your preference.

**Billing.** Every new Codex chat starts with **ChatGPT subscription**. Only the owner can select **Project key (paid API)** before the first message. This connection uses its default model. A new chat resets the connection even when Codex remains selected.

1. Choose **Use in chat** beside a workspace or choose **New chat**. Select the workspace, coding agent, available model and reasoning effort. An existing conversation stays with its original workspace and provider. Start a new conversation to switch.
2. Press Enter to send or Shift+Enter for a new line. The server runs one turn at a time. Follow response previews, commands, results, plans, file changes and diffs as the agent reports them. Open an activity row to inspect its details. Codex uses App Server and DeepSeek uses ACP.
3. Review each request before choosing **Allow once** or **Decline**. Reply to non-secret questions in the conversation. A pending decision can wait for your return. Git transfers have a separate approval and timeout.
4. Use **Stop task** to interrupt. Check the checkout and remote before retrying. Completed edits and submitted transfers may survive interruption. Restarting the server marks unfinished work interrupted and preserves the conversation without replaying the prompt.

The transcript renders Markdown, including headings, lists, links, tables and code. Use **Copy message** for the source or a code block's own copy button for just that block. Supported languages have syntax highlighting. Wide tables and code scroll inside the message. The layout adapts to browser width. If copying fails, check clipboard permission. [Chat behavior](../openspec/specs/remote-codex/spec.md) | [DeepSeek behavior](../openspec/specs/deepseek-chat/spec.md)

## Tasks and queue

Open **Tasks** in Workspace or **All tasks** in the side menu. Developers see their own launches. The owner sees all accounts. Each accepted coding turn has a separate ID, even in a continuing conversation. History starts with the first launch recorded by the server. Use **Conversations** in the chat panel to reopen earlier chats. Tasks also records repository clones and direct Git changes. Read-only status checks and previews are excluded. Agent Git activity appears inside its parent conversation.

Filter by status and browse 25 launches per page. The list shows the project, operator, operation, model and effort or Git branch where available, submission or start time, finish time and duration. Times use the browser's local time zone. Open a conversation to see the result. The task list omits prompts, credentials and command output. Forgetting a workspace removes its linked tasks and chats.

The server runs one coding turn at a time. Start an independent conversation to submit another task. Up to 32 turns can wait across all accounts. The scheduler rotates between users with work waiting and preserves submission order for each user. For example, if Alice is running and both Alice and Bob have queued turns, Bob runs next. A turn waits while the worker is busy, a clone or Git change is active, or Linux capacity is insufficient. A second message to an already active conversation is refused. The queue checks the project and the DeepSeek key again before dispatch.

On Linux, admission requires at least 512 MiB of free space on the checkout volume, available RAM of 2560 MiB for Codex or 2048 MiB for DeepSeek, and a one-minute load average below the CPU count. These estimates include a memory reserve. Builds may need more. Local non-Linux development uses serial execution without these Linux metrics. The service retries blocked turns every five seconds.

Cancel a queued turn or request interruption of an active one. **Stop all** targets the visible account scope across all pages. The owner can stop all users. Developers can stop only their own turns. A clone or direct Git operation runs to its own completion or timeout. After a restart, queued and running tasks are recorded as interrupted. Review the checkout before resubmitting. [Task requirements](../openspec/specs/task-history/spec.md)

## Develop from an OpenSpec change

OpenSpec and OpenSpec Workbench are separate tools for the repository. See [Workbench runtime](linux.md#workbench-runtime) for the optional isolated project checks. AgentGate can work on their files and run available project commands through the coding agent. Install the tools for the intended user and check the project's conventions first.

1. Open the trusted checkout on the VM. For this repository, run `npm ci` and `npm run diagnose` from its root. Other projects may use different scripts.
2. Create and review a proposal, design, delta specifications and tasks. Use `npx openspec validate <change-name> --strict` to validate the change. To inspect it in OpenSpec Workbench, run `npm run workbench` separately. Use the printed local URL. For remote viewing, keep the service on loopback and use a separate authorized SSH forward for its port.
3. Open **Workspaces / OpenSpec**. A new clone gets a local Git name and email if either field is missing. For an existing checkout, choose **Set local Git author**. The defaults are AgentGate Workbench and agentgate@localhost. Existing values are preserved.
4. Choose **New change** or select an active change. **Prepare run** offers Propose, Review, Update plan, Apply and Verify. Select Codex or DeepSeek and give the agent a note. Apply and Verify need up to 12 relative text file paths, one per line. Include new files by name. Review the plan before selecting Apply.
5. The stage runs in the background. Use **Tasks** to stop a run. Review the before and after text and choose **Apply reviewed changes** to write the exact preview. A different branch, revision or input file invalidates the preview. For **Verify**, select existing Go files from one package to run its tests automatically before the agent reviews the selected files. The saved report includes the package, status, duration and expandable output. A failed build, test failure, timeout or run without passing tests stops verification before agent review. Changes to package files or module metadata invalidate the approval. Other file selections show **Inspection only**. Run the full project checks separately.
6. Review the implementation and finish the tasks. **Archive** runs OpenSpec on a temporary copy and validates the synchronized specifications. Approve the archive preview, then use **Git** to inspect and commit the files. For delegated Codex reviews, follow AGENTS.md and use the per-change review setting. Pushes and merges use the regular Git and forge controls. See the [OpenSpec runbook](../openspec/README.md).

## Git, review and CI

| Goal | Where to start |
| --- | --- |
| Set a Gitea address or save a GitHub, GitLab.com or Gitea account | [Settings / Credentials](git.md#direct-connections). Match the exact origin. Use a scoped token and review **Use automatically**. |
| Test a saved account without making a write | [Connection checks](git.md#check-saved-access). Inspect authentication, Git read and write discovery, and repository API permissions separately. |
| Commit or synchronize | [Git](git.md#commit-pull-and-push) beside a workspace or in the chat header. Inspect diffs, select whole files, enter author and message, create or switch branches and choose a remote. |
| Ask the agent to pull or push | [Managed transfers](git.md#git-from-chat). Enable automatic use for the matching account. Review each remote, branch and revision. |
| Create, edit or close a PR, review changes, inspect CI, rerun jobs, manage branches or merge | [Repository tools and permissions](git.md#pull-requests-and-ci-from-chat). Use the existing remote name. Sensitive operations require a fresh decision. |
| Work with GitLab.com | [Merge requests, approvals, pipelines and jobs](git.md#gitlabcom). Use the project-local MR number and the pipeline and job IDs. |

For example, ask "Inspect the open pull requests on origin and summarize the latest CI failures. Do not write anything." After review, ask for a merge only when the exact head has passing checks, required reviews and provider approval. If the provider accepted a request but the final result is uncertain, inspect the PR or MR before retrying. [Merge verification](../openspec/specs/workspace-git/spec.md#requirement-accurate-merge-receipts)

## Operations and reference

- [Installation, backup, rollback and service limits](linux.md) and [security boundaries](../SECURITY.md).
- [Architecture](architecture.md) and [REST API](../api/openapi.yaml), including health, account management, folders, settings, clone jobs, chat events, decisions and interruption.
- [Workspace catalog](../openspec/specs/workspace-catalog/spec.md), [private host](../openspec/specs/private-host/spec.md), [repository cloning](../openspec/specs/repository-clone/spec.md) and [Git credentials](../openspec/specs/git-credentials/spec.md) define the supported behavior.
- [Project checks](../CONTRIBUTING.md), [CI runner setup](ci.md) and [publication from Gitea](publication.md).

## Design prototype

The workbench uses the reviewed layout with live data. The prototype's scenarios and sample projects are replaced by actual server readings and registered workspaces.

- **Servers** shows the current connection and local SSH profiles. Add a profile with **Add server** or edit it in **Settings**. The wizard prepares commands for an SSH client. The administrator checks the target, transfers the package and applies the installation or upgrade. Profiles contain no passwords or keys. Each browser session connects to one server over a private tunnel. **All tasks** covers the current server and the signed-in account's scope.
- **Workspace** opens chat. Select a count or label in the summary to open workspaces, running tasks or agents. While visible, the task count refreshes every four seconds and the catalog every 30 seconds. Use **Workspaces** for registration, clone and Git, or **Tasks** for history and cancellation. The conversation button opens the saved chats. Drag the message field to resize it. The server keeps running after the browser closes.
- **Resources** reports Linux memory, one-minute load per logical CPU, free disk space, the workspace root and installed tools. It refreshes every minute while visible. Select a workload profile to compare current readings with estimates. The two-run profile estimates capacity. The coding queue remains serial. Use **Check** to refresh immediately.
- **OpenSpec** appears in Workspaces for the owner when the required Linux runtime is detected. It checks the project structure, lists active changes and offers initialization, validation and diagnostics. **Prepare run** opens the stage selector and shows the latest report. See [the workflow](#develop-from-an-openspec-change) for approvals, file scope and archiving.
- **Settings** contains server connection details, workspace storage, agent and Git credentials and appearance. The administrator performs storage migration and agent installation outside the browser. **Test token** checks a DeepSeek key against the provider without starting inference. A rejected saved key disables chat until replacement or a successful check. The rejection cache resets on restart.
- **Help** links message identifiers to the relevant troubleshooting guide.
