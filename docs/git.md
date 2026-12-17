# Repository cloning

## Direct connections

Install Git on the server. The owner can clone GitHub HTTPS repositories without additional flags. Use `-gitea https://git.example.org` to enable one Gitea origin. In the systemd installation, set `GIT_FLAGS="-gitea https://git.example.org"` in /etc/agentgate/git.env. Install all units, reload systemd, enable agentgate-git.socket and restart AgentGate when idle. The clone worker runs under the same unprivileged user as the coding worker. Without a Git socket the local server executes Git itself.

Paste an HTTP(S) clone URL without credentials or enter owner/repository with the intended provider selected. Use **Private repository** for a short-lived repository read token. Gitea requires the username as well. Tokens go through the trusted server and into the Git process environment for that operation only. No credential helper, redirects, SSH URLs, arbitrary hosts, submodules or LFS downloads. GitHub always uses HTTPS. Only configure HTTP for a trusted private network. On an HTTP LAN the final hop to Gitea is unencrypted. Prefer HTTPS.

One clone runs at a time with a 15 minute timeout. Check disk space before cloning. Folder names must be a single safe component. Existing directories are never replaced. Success adds a Codex workspace. Review its contents before running code. A server restart may leave a folder behind. Inspect it before using Add workspace. The status endpoint keeps the current or last job in memory.

## Optional LAN relay

When only the laptop can reach Gitea, run the companion on that laptop. It accepts mutual TLS on 127.0.0.1:18789 and forwards only smart HTTP upload-pack discovery and fetch requests to the configured origin. No API, browser cookies, ambient Git credentials or push operations are forwarded.

1. Build `go build -o bin/git-relay ./cmd/git-relay`. Generate a dedicated private CA and separate server and client certificates with serverAuth and clientAuth usage. Include IP SAN 127.0.0.1 in the server certificate. Restrict key access. Keep the server private key on the laptop. Install the CA and client certificate and key in a root-only server directory. Renew before expiration.
2. Run `git-relay -gitea https://git.example.org -ca ca.pem -cert server.crt -key server.key` on the laptop. Keep the normal UI tunnel separate. Use a separate SSH identity limited to remote forwarding on this loopback port with no shell or other forwarding. Use `ssh -NT -o ExitOnForwardFailure=yes -R 127.0.0.1:18789:127.0.0.1:18789 relay@server`. Keep both running for the transfer.
3. Set `GIT_FLAGS="-gitea https://git.example.org -git-relay https://127.0.0.1:18789 -git-ca /etc/agentgate/tls/ca.pem"` on the server. Add this drop-in to agentgate-git@.service:

```ini
[Service]
LoadCredential=ca.pem:/etc/agentgate/tls/ca.pem
LoadCredential=ca.pem.crt:/etc/agentgate/tls/client.crt
LoadCredential=ca.pem.key:/etc/agentgate/tls/client.key
```

Reload units and restart the idle web process. Without systemd credentials the worker reads the CA path and its .crt and .key siblings. The checked-out origin stays the original Gitea URL. The relay is scoped to cloning. Subsequent Git fetch and push require their own network route and credentials.
