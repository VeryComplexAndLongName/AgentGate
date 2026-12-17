# Private Linux deployment

Use a dedicated host or VM for trusted repositories. The example uses Ubuntu 22.04 and systemd. The server and laptop must both reserve 127.0.0.1:8787. Keep this port off the public network. SSH provides encryption and host authentication, so no HTTP reverse proxy or public TLS certificate is required.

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
4. Use a separate public key per laptop. Restrict its SSH account to local TCP forwarding, PermitOpen 127.0.0.1:8787, no agent forwarding, stream-local forwarding or interactive sessions. Verify the host key independently. Forward the same port on each laptop:

```sh
ssh -NT -o ExitOnForwardFailure=yes -o ServerAliveInterval=30 -L 127.0.0.1:8787:127.0.0.1:8787 user@server
```

5. Read /var/lib/agentgate/setup-code privately as administrator. Open http://127.0.0.1:8787 and enroll the owner. Use **Agents** to authorize the server through OpenAI. Confirm the account and plan before sending messages. Test a harmless change in a disposable project, disconnect, reconnect and inspect the conversation. Sign out of ChatGPT before retiring a host. Revoke lost SSH keys and change the owner password to invalidate browser sessions.

## Maintenance

Check free disk space, SQLite size, provider session logs, tool caches and pending work. Avoid restarting during an active turn. Stop the service and both sockets before backing up. Check that worker instances have exited. Save the previous binary, units, project contents, application data and worker state separately with encryption and restricted access. Never put backups in Git. For rollback, stop both services, restore matching binaries, units and data with original permissions, reload systemd and start again. Review project changes independently before restoring any files. Verify health, owner access and chat history before resuming work.
