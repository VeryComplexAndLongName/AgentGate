# Private Linux deployment

Use a dedicated host or VM for trusted repositories. The example uses Ubuntu 22.04 and systemd. The server and laptop must both reserve 127.0.0.1:8787. Keep this port off the public network. SSH provides encryption and host authentication, so no HTTP reverse proxy or public TLS certificate is required.

## Server package

From a clean, checked source revision, run `npm ci` and `npm run package:linux` with Go, Node.js and tar available. The archive and its SHA-256 file appear in `bin/`. The binary includes the UI. The manifest identifies the version, build and revision. The bundle contains the systemd units, an optional DeepSeek worker script and a fresh-install script. Supply the official Codex CLI, Git and bubblewrap separately.

Transfer the archive and checksum to a trusted directory on a dedicated Linux amd64 VM over SSH. Verify the checksum against the trusted release before extracting. In the following example, set `bundle` to the actual archive filename.

```sh
sha256sum -c "$bundle.sha256"
tar -xzf "$bundle"
cd "${bundle%.tar.gz}"
bash install-linux.sh --check
sudo bash install-linux.sh --install
```

The check verifies package files, platform, systemd, dependencies, the free port, service accounts, available RAM and disk space. Installation creates the users and project root, installs services and checks health. It refuses to overwrite an existing deployment. If a step fails, inspect the partial state before retrying. Complete the private tunnel and enrollment steps below.

### Optional VS Code editor

The base package includes installer scripts and service templates. The target downloads code-server 4.151.0 directly from GitHub over HTTPS, verifies the pinned SHA-256 and removes the archive and temporary files. Allow 1 GiB free under /opt for staging and extraction. The extracted runtime uses about 616 MiB. Only Linux amd64 with systemd, Bubblewrap and unprivileged user namespaces is supported. The standard installation uses /var/lib/agentgate for data.

To include the editor on a fresh VM, select **Install code-server** in **Add server** or run these commands from the verified package directory. Replace the root with the actual deployment path.

```sh
bash install-linux.sh --check /srv/agentgate/projects --with-code-server
sudo bash install-linux.sh --install /srv/agentgate/projects --with-code-server
```

For an existing VM use **Settings / Servers**, choose the server, and run the displayed commands over SSH as administrator on that host. Use the verified package matching the installed binary. The browser prepares these commands and does not store SSH credentials.

```sh
bash install-code-server.sh --check /srv/agentgate/projects
sudo bash install-code-server.sh --install /srv/agentgate/projects
curl -fsS http://127.0.0.1:8787/api/v1/health
```

Check for `"editor":true`. For clients using VS Code, add a second local address to the same SSH tunnel. Both forwards use the same server port and the existing PermitOpen rule.

```sh
ssh -NT -o ExitOnForwardFailure=yes -L 127.0.0.1:8787:127.0.0.1:8787 -L 127.0.0.2:8787:127.0.0.1:8787 user@server
```

Refresh AgentGate, then select **Open in VS Code** next to the workspace. Allow the new tab. If the editor cannot connect, check the second forward and confirm both addresses reach the same server. Use separate browser profiles for different users. Each editor process mounts only the selected directory at /project. Its home, settings and extensions are temporary. Save files before closing the tab, restarting the server or removing the editor. The owner worker runs as agworker and Developer workers run as agentgate, using only private Developer projects. The editor uses a Unix socket, an isolated network and no exposed TCP port. Up to four sessions can run at once. Allow up to 1 GiB per worker. Inactive instances expire after 20 minutes.

For coding agents, choose **Open in VS Code with agents** on a trusted workspace and confirm access. Click **AgentGate** in the status bar or run **AgentGate: Open Agent Chat** from the command palette. The owner and Developers can select Codex or DeepSeek. Developers connect their own ChatGPT account in Agents. Configure accounts in AgentGate first. The bundled extension uses the existing chat queue and saves conversations in AgentGate. For the owner, Codex defaults to **ChatGPT subscription** in VS Code. Select **Project key (paid API)** before sending the first message to use the configured key. Use **New chat** to switch agents or connections. New chats use your last selected agent in either interface, with DeepSeek as the initial default. Choose Codex in the AgentGate panel before sending to use Codex. Each new chat resets the connection to ChatGPT. Choose a model and reasoning effort for each DeepSeek or subscription Codex message. Available levels depend on the model. The web chat and VS Code share your last selection per agent across projects on this server. Opening a saved chat keeps its own choices until you change them. Unavailable settings fall back to the supported default. The project connection uses its default model. Review approval requests in AgentGate. A new editor instance starts a fresh panel. Closing a tab does not cancel a running task.

The agent launch gives the entire editor sandbox access to paid requests for that workspace. Use the regular editor button for sessions that should have no access to stored connections.

**Trust this repository in VS Code** is enabled by default for each user and workspace. The editor applies the preference when the isolated process starts. In a trusted session the editor can run project tasks and extensions. Clear the checkbox to start in Restricted Mode. Changing the setting for an open workspace asks for confirmation before closing that user's editor sessions. Save your files first and reopen the editor from AgentGate. The preference survives logout and restart. Forgetting a registration also removes the preference.

The editor has no general internet route. Its private proxy supports HTTPS CONNECT on port 443 to api.deepseek.com for owners and Developers. Owners can also reach api.openai.com, auth.openai.com and chatgpt.com. The worker passes HTTP_PROXY and HTTPS_PROXY to the editor and its extensions. Applications must support these settings. The proxy does not supply API keys, copy AgentGate credentials or install extensions. Sign in separately in the extension. The isolated editor home is temporary. Extension marketplaces and other hosts remain outside the permitted routes.

To remove the managed runtime, save all edits and run:

```sh
sudo bash install-code-server.sh --remove
curl -fsS http://127.0.0.1:8787/api/v1/health
```

This closes editor sessions, removes the two activation sockets and their templates, and preserves registered projects, account data and the base application. Check for `"editor":false` and remove the extra forward. If the optional download fails on a fresh installation, the base server remains available. Retry the separate installation after fixing the reported error. Include the editor units when changing workspace roots or stopping workers for maintenance.

### Upgrade an existing server

Check **Tasks** for running or queued work. Wait for all jobs to finish. Follow [Maintenance](#maintenance) to stop the service and sockets, verify that workers exited and back up the existing installation. Verify the new package and its checksums. Compare the unit files with the installed configuration and retain local paths, worker settings and overrides. Replace the server binary as root, then restart the enabled sockets and service. Check the version and build in the header or at `/api/v1/health`. Keep the old binary and matching data backup until verification is complete.

## Installation

1. Build the embedded UI and server as described in the README. Use the Linux target and CGO_ENABLED=0 when cross-compiling. Install the executable as root-owned /opt/agentgate/agentgate. Install an official Codex CLI (tested with 0.164.0). Point /opt/agentgate/codex/bin-root at the platform directory containing bin/codex and codex-path. Adjust PATH for any additional toolchains. Install Git and bubblewrap. Preserve verified tool archives outside project directories for reuse.
2. Create separate system users with private homes and provision projects. For example, as the administrator:

```sh
useradd -r -U -m -d /var/lib/agentgate -s /usr/sbin/nologin agentgate
useradd -r -U -m -d /var/lib/agworker -s /usr/sbin/nologin agworker
chmod 700 /var/lib/agentgate /var/lib/agworker
install -d -o agworker -g agentgate -m 2750 /srv/agentgate/projects
sudo -Hu agworker sh -c 'umask 0027 && cd /srv/agentgate/projects && git clone https://github.com/VeryComplexAndLongName/AgentGate.git'
```

3. Review the [units](../deploy/systemd) for local paths and resource limits. Add other sensitive host paths to InaccessiblePaths. Copy them to /etc/systemd/system. Run `systemctl daemon-reload` and `systemctl enable --now agentgate-git.socket agentgate-codex.socket agentgate.service`. Verify with `systemctl is-active agentgate agentgate-codex.socket` and `ss -ltn`. See [Git sources](git.md) for optional Gitea configuration. The socket owner should be agentgate, mode 0600. Worker instances start per connection. Never run a second server against the same SQLite file.
4. Use a separate public key per device, including phones. Restrict its SSH account to local TCP forwarding, PermitOpen 127.0.0.1:8787, no agent forwarding, stream-local forwarding or interactive sessions. Verify the host key independently. Forward the same port on each device. For mobile clients see [Switch between devices](workflows.md#switch-between-devices).

```sh
ssh -NT -o ExitOnForwardFailure=yes -o ServerAliveInterval=30 -L 127.0.0.1:8787:127.0.0.1:8787 user@server
```

5. Read /var/lib/agentgate/setup-code privately as administrator. Open http://127.0.0.1:8787 and enroll the owner. Use **Agents** to authorize the server through OpenAI. Confirm the account and plan before sending messages. Test a harmless change in a disposable project, disconnect, reconnect and inspect the conversation. Sign out of ChatGPT before retiring a host. Revoke lost SSH keys and change the owner password to invalidate browser sessions.

## Maintenance

Check free disk space, SQLite size, provider session logs, tool caches and pending work. Avoid restarting during an active turn. Stop the service and both sockets before backing up. Check that worker instances have exited. Save the previous binary, units, project contents, application data and worker state separately with encryption and restricted access. Never put backups in Git. For rollback, stop both services, restore matching binaries, units and data with original permissions, reload systemd and start again. Review project changes independently before restoring any files. Verify health, owner access and chat history before resuming work.

## Git credential key

Configure the web service before saving the first Git account. Generate a 32-byte random key once as root. Keep a separate protected backup. Do not mount the key in the Git or coding worker.

```sh
install -d /etc/agentgate
(umask 077; set -C; head -c 32 /dev/urandom > /etc/agentgate/git.key)
systemctl edit agentgate.service
```

For the supplied unit use the following drop-in. Preserve custom ExecStart flags if present.

```ini
[Service]
LoadCredential=git.key:/etc/agentgate/git.key
ExecStart=
ExecStart=/opt/agentgate/agentgate -data /var/lib/agentgate -root /srv/agentgate/projects -codex-socket /run/agentgate-codex.sock -git-socket /run/agentgate-git.sock $GIT_FLAGS -git-key /run/credentials/agentgate.service/git.key
```

Reload systemd and restart the idle service. Without `-git-key`, the server creates `git-credentials.key` inside the private data directory on first save. In that case back up the key separately and restrict access to the directory. To migrate existing credentials, use that same key as the systemd credential. A missing or incorrect key prevents decryption. Restore the original key or delete the affected entries, provision a new key and save fresh tokens.

## Workbench runtime

The optional package script installs the pinned OpenSpec and Workbench CLI under /opt/agentgate/workbench. Use the verified archive and the root-owned Node.js runtime at /opt/agentgate/node. Check the target VM and confirm the installation in a private administrator terminal.

```sh
bash install-workbench.sh --check
sudo bash install-workbench.sh --install
```

The installer stages packages and removes its temporary cache. It refuses to overwrite an existing runtime. Recheck **Resources**. The Git worker runs the fixed CLI commands inside Bubblewrap with only the selected checkout, read-only tools and a temporary home. Validation and diagnostics use a read-only project mount. Initialization can create files in the selected checkout. Review the current branch first. The isolated checks have no provider credentials. For assisted stages, the owner needs a signed-in Codex worker or a saved DeepSeek key and the isolated dsh runtime. AgentGate runs the bundled Workbench server on a private loopback interface in a disposable namespace. Its temporary Git checkout contains the OpenSpec tree, selected files and the Go test inputs for Verify. The snapshot is limited to 2 MiB and 1000 files. The stage prompt is limited to 128 KiB and the combined preview to 256 KiB. Only an approved preview reaches the Git worker.

Go verification requires a trusted root-owned toolchain at /opt/agentgate/go with a compatible version. The runner uses a separate offline Bubblewrap namespace with a read-only copy of the selected package's Go files and root go.mod and optional go.sum. It runs go test with one build worker, a fresh cache, CGO disabled and no downloads. Allow up to two minutes for compilation and tests, including a 30-second test timeout. Packages requiring files outside the snapshot or external modules can fail. The output limit is 512 KiB. Only explicitly listed source files are sent for agent review.

For a fresh deployment, pass the desired new directory under /srv as the second argument to both install-linux.sh modes. Use simple folder names under a trusted, root-owned parent. The installer applies the same path to the service units. For existing deployments, stop jobs, back up data and preserve the original root. A root change requires copying hidden files, verifying links and ownership and updating registrations and all worker paths together.

## Shared coding connections

The owner manages both keys in **Settings / Credentials**. Developers share DeepSeek. Each Developer signs in under Agents with their own ChatGPT account using the device flow. New owner Codex chats default to ChatGPT in both the browser and VS Code. Select **Project key (paid API)** before sending the first message to use the project key. Existing project chats keep their connection. The owner's existing subscription chats continue through the private subscription worker. Removing the project key prevents further project turns. New owner chats then use the subscription. API calls are billed to the project.

On existing installations, install the matching agentgate-project-codex.socket and agentgate-project-codex@.service units from the release. Set the workspace root as for the other units. Reload systemd and enable the socket with `systemctl enable --now agentgate-project-codex.socket`. Make sure the official CLI is available at /opt/agentgate/codex/bin-root/bin/codex. The project worker uses a separate profile under /var/lib/agworker/.agentgate-project. The private Developer worker uses the same CLI in Bubblewrap. Protect the private codex-profiles directory in the server data. Each Developer has a separate CLI profile. The worker uses a restricted network proxy and an explicit permissions profile that denies access to the private profile for sandboxed commands. The server forwards Responses requests using the project key and the worker only sees a temporary ticket.

## DeepSeek coding worker

**Developer accounts.** Install Bubblewrap at /usr/bin/bwrap and the supported Node and dsh runtime at /opt/agentgate/node and /opt/agentgate/deepseek. Allow unprivileged user namespaces for the AgentGate service. Use root-owned, read-only runtime directories. The application starts an isolated worker for each Developer turn. It mounts one private project and its session home under the application data directory. No owner sockets or host network are available inside this worker. Back up these directories with the server data. Check memory and process limits for the web service because the isolated worker runs in its cgroup. Test with a disposable project and the shared connections before granting access.

**Owner setup.**

This optional worker uses the official [DeepSeek Harness CLI](https://github.com/deepseek-ai/deepseek-harness) over ACP. It shares registered Codex project folders. Budget at least 2 GiB for the CLI and package cache, plus space for repositories, build tools and session history. With Node 24.21.0 on PATH, install from a trusted checkout as administrator:

```sh
install -d /opt/agentgate/deepseek
npm install --prefix /opt/agentgate/deepseek --save-exact --no-audit --ignore-scripts @deepseek-ai/dsh@0.2.2-rc.5
install -m 0644 deploy/deepseek-worker.sh /opt/agentgate/
install -m 0644 deploy/systemd/agentgate-deepseek* /etc/systemd/system/
systemctl daemon-reload
systemctl enable --now agentgate-deepseek.socket
```

Keep the installation root-owned. Retain the generated package lock and cache. Use the private web key configured above. Append `-deepseek-socket /run/agentgate-deepseek.sock` to the web ExecStart in that drop-in, reload systemd and restart the idle web service. Do not put an API key in the unit. Open **Settings / Credentials**, add a DeepSeek API key and choose DeepSeek in a new chat. The saved status only indicates local configuration. Sending a prompt incurs [provider charges](https://api-docs.deepseek.com/quick_start/pricing/).

This version supports the pinned profile's V4.1 Flash and V4 Pro routes. The harness resumes the server session in the same project on each follow-up. Stop interrupts the connection. Review changes in Git before continuing. Pin and test CLI upgrades against a disposable account and isolated endpoint first.
