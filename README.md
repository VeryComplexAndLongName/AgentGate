# AgentGate Workbench

A self-hosted web workspace for coding agents. Register project folders, choose a preferred CLI for each folder and check which tools the server can find.

![AgentGate Workbench in a browser](docs/workspaces.png)

**Local preview.** This build supports a single trusted user on the server. It detects OpenAI Codex and Claude Code on PATH. It does not sign in, launch agents, start chats or send project data to providers. Keep it on loopback.

## Build and run

Install Go 1.27.5 and Node.js 24.21 with npm. From the repository root run

```sh
npm ci
npm run check
```

Start `./bin/agentgate` on Linux or `.\bin\agentgate.exe` on Windows. Open [the local workbench](http://127.0.0.1:8787). The binary includes the web client. Node.js is only needed during development and builds.

1. Open **Agents** and check discovery. Restart AgentGate after changing the server's PATH.
2. Select **Add workspace** and enter an existing absolute directory on the server.
3. Pick a preferred agent. A missing CLI can still be selected for later use.
4. Reload to check persistence. The trash control forgets a registration and leaves files untouched.

Use `-port 8787` to choose a loopback port and `-data <private-directory>` to choose the database location. The default is `AgentGate/catalog.db` under the OS user configuration directory. The database contains paths and preferences. Close the app before copying it.

## Development

- [Design and milestones](docs/architecture.md)
- [REST contract](api/openapi.yaml)
- [OpenSpec and Workbench](openspec/README.md)
- [Contributing and checks](CONTRIBUTING.md)
- [Publishing from Gitea](docs/publication.md)
- [Security and limitations](SECURITY.md)

Gitea is the source of truth. GitHub hosts published snapshots. Development, code review and CI take place in Gitea.
