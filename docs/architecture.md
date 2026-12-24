# Architecture and milestones

The Go process serves embedded Vite assets and the HTTP API from one listener. React consumes the same contract available to local clients. One SQLite connection serializes catalog writes. The unique path key handles concurrent submissions and case differences on Windows. Directory symlinks are resolved before insertion.

## Access and execution

A private bootstrap file gates creation of the only owner. Browser sessions use random HttpOnly SameSite=Strict cookies. SQLite stores only their SHA-256 digests. Passwords use PBKDF2-HMAC-SHA256 with a fresh salt and 600000 iterations. Every write requires X-AgentGate: 1. Viewers can read the owner catalog and agent availability. Developer roles, private workspace ownership and encrypted personal keys are stored in separate tables. Existing registrations remain with the owner. The API scopes queries and stop requests to the session identity.

Discovery checks PATH or a configured worker socket. Codex uses the App Server v2 JSON lines protocol over child process stdio or a private systemd socket. Before every turn the adapter requires ChatGPT, validates model and reasoning effort, starts or resumes a thread and checks the OpenAI provider, workspace-write sandbox and on-request user approvals. Unknown requests are rejected. Only single non-secret questions are supported.

DeepSeek uses the Harness CLI over ACP through a separate worker socket. The server forwards inference through a temporary loopback capability for the turn. Both adapters emit shared transcript events. Visible response fragments can precede the final saved message. The DeepSeek adapter reconciles the final ACP response and omits private thinking.

The optional Git integration provides six turn-scoped MCP tools for registered remotes. A separate Git worker uses the matching saved account for authorized requests. See [Git from chat](git.md#git-from-chat) for permissions, verification and the optional LAN relay.

The server owns a single active turn and a bounded queue. Each accepted message and its task record are committed together in SQLite. The queue holds execution parameters in memory and checks resources before dispatch. The last account to start a turn moves behind other waiting accounts. Each account retains its own submission order. A Developer turn starts a private Bubblewrap namespace and uses a disposable Unix socket to reach its inference broker. Polling by event ID allows multiple browsers to reconnect. Text deltas are batched and the completed message supersedes its preview. Individual event bodies are limited to 64 KiB. Pending approvals are held in memory with unique decision IDs. Startup marks unfinished tasks and chats interrupted without replay. Removing a registration also removes its linked chat records and tasks.

See [Linux operations](linux.md) for private SSH transport and service limits and the [feature guide](workflows.md) for setup and usage.
