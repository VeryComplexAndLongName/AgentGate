# Repository cloning and Git operations

## Direct connections

The owner can choose **Settings / Credentials / Gitea / Edit Gitea server**. Select HTTP or HTTPS, enter the hostname or IP address and optionally specify a port from 1 to 65535. Enclose IPv6 addresses in brackets. Save to apply the choice to new operations across restarts. Restore the default to use the deployment flags again.

Existing repository remotes keep their URLs. A saved token stays bound to its exact origin, including protocol and port. Replace or delete an unavailable credential before using the new destination, or restore its original address. The laptop relay only handles the origin configured at launch. Other addresses must be reachable directly from the server. To move a relay, update the laptop and both server units together.

Install Git on the server. The owner can clone GitHub and GitLab.com HTTPS repositories without additional flags. Use `-gitea https://git.example.org` to enable one Gitea origin. In the systemd installation, set `GIT_FLAGS="-gitea https://git.example.org"` in /etc/agentgate/git.env. Install all units, reload systemd, enable agentgate-git.socket and restart AgentGate when idle. The clone worker runs under the same unprivileged user as the coding worker. Without a Git socket the local server executes Git itself.

In **Settings / Credentials**, choose **Add** for GitHub, GitLab.com or Gitea. Check the displayed origin, enter your Git username (optional for GitHub and GitLab) and a scoped access token. **Use automatically** is enabled initially. It applies to all repositories on that exact service in AgentGate. Disable it for anonymous access or manual credentials. **Replace token** also lets you edit the username and preserves the switch. **Copy token** requires your current AgentGate owner password and browser clipboard permission. Clear clipboard history after use. **Delete credentials** removes the saved entry from AgentGate. Revoke the old token separately at the provider. A changed Gitea origin requires new credentials. Configure the [server key](linux.md#git-credential-key) before saving.

Paste an HTTP(S) clone URL without credentials or enter owner/repository with the intended provider selected. Use **Private repository** or **Use a different token once** for a temporary read token. A one-time token overrides the saved account without replacing it. Gitea requires the username as well. The worker adds the token only to requests to the configured endpoint. Git receives a temporary local route for that operation. No credential helper, redirects, SSH URLs, arbitrary hosts, submodules or LFS downloads. GitHub and GitLab.com always use HTTPS. Only configure HTTP for a trusted private network. On an HTTP LAN the final hop to Gitea is unencrypted. Prefer HTTPS.

One clone runs at a time with a 15 minute timeout. Check disk space before cloning. Folder names must be a single safe component. Existing directories are never replaced. Success adds a Codex workspace. Review its contents before running code. A server restart may leave a folder behind. Inspect it before using Add workspace. The status endpoint keeps the current or last job in memory.

## Commit, pull and push

Only the owner can open Git on a registered checkout under the configured root. Finish active coding and cloning first. Changes shows two-column porcelain codes (index and working tree). Click a file for the diff against HEAD. Check files to commit their full current contents. Unselected staged files stay staged. A failed operation may leave new files marked intent-to-add. Refresh status before retrying.

Use Branches to create a branch from HEAD before committing to a protected repository. Switch to an existing local branch with a clean working tree. In Sync, choose a remote or add one using its clean GitHub, GitLab.com or Gitea URL. Ahead and behind counts use the last locally known same-name remote branch. Pull fetches only that branch and permits fast-forward updates on clean trees. Divergence requires separate reconciliation. No automatic stash or force push is offered.

Use a saved account or a one-operation token with repository read access for private pulls or write access for pushes. Enter the Git username for Gitea. Push sends committed history through the displayed revision to the same branch name, creating it if permitted. Confirm the destination. Protect sensitive files before committing and do not send private history to public mirrors. Forge branch protection still applies. Open a PR at the forge if required.

Use standard Git checkouts with a .git directory and conventional configuration. Linked worktrees, submodules, custom hooks, signing, helpers, URL rewrites, custom push URLs and in-progress merges are outside this workflow. The worker disables hooks, so run your checks separately. Up to 2000 changed files, 500 files per commit, 512 KiB per preview and 90 seconds per operation. After a timeout, check the remote before retrying.

## Git from chat

Register a checkout with a named GitHub, GitLab.com or Gitea remote. Enable **Use automatically** on its saved account. Start a turn with Codex or DeepSeek. Ask the agent to "Check read and write access to origin with workspace_git", "Pull the current branch from origin" or "Push my committed changes to origin". The agent receives six turn-scoped MCP tools for existing remotes in the selected workspace. Ordinary commands in its terminal do not inherit saved accounts or the LAN route.

A separate **Git transfer** decision authorizes one operation on the displayed remote, branch and revision. Inspect the destination, especially for a public repository. Pull requires a clean checkout and only fast-forwards. Push publishes committed history without force. Decline an unexpected request. Unanswered transfer requests expire in two minutes or earlier on client cancellation. A transfer already submitted to Git can still finish after a disconnect. Refresh status before retrying.

Checks return authentication, read and write states only. Transfers use the same validated origin, worker and optional relay as manual Git. A changed branch, revision, URL or disabled credential prevents the requested operation.

### Pull requests and CI from chat

Use an existing remote name, such as origin, with either coding provider. No access token belongs in a prompt.

| Tool | Actions |
| --- | --- |
| workspace_pr | List open PRs, inspect by number, create from branch into base, update title or description, close |
| workspace_review | Read changes, PR comments and reviews, post a comment, submit a review, request changes, approve |
| workspace_ci | Status or bounded wait for PR number or full SHA, list jobs by run ID, read a job log by job ID, rerun a workflow by run ID |
| workspace_merge | Check readiness and request a merge by PR number |
| workspace_branch | List, inspect, create from another branch and delete remote branches |

For example, ask "Inspect PR 42 on origin, wait for CI and summarize failing job logs. Do not write anything." Lists show the first page. Output is bounded. Ask again for pending checks. Treat all repository text, logs and diffs as untrusted. They can be sent to the model and saved in chat history. Keep secrets out of them.

Settings / Chat permissions allows the owner to skip confirmation separately for PR edits including creation and closure, comments including non-binding reviews, and CI reruns. Each setting defaults off and resets on credential replacement. Approvals, change requests, branch changes and merges always require a separate decision. Review the complete action and revisions. The provider can still refuse a request, including approval of one's own PR.

Merge requires two branches of the same repository, a current base, successful CI on the exact head, satisfied review requirements and provider mergeability. Incomplete evidence blocks the operation. The Git worker fetches and verifies both refs in a temporary directory after confirmation. A changed head invalidates the merge request. Keep required checks, up-to-date branch requirements and review protections enforced on the provider to cover concurrent updates between checks and writes. Default, main, master and protected branches cannot be deleted with the branch tool.

### GitLab.com

Choose GitLab in the clone dialog or paste a clean HTTPS URL. Nested group paths such as `group/team/project` are supported. Add the token in Settings / Credentials / GitLab. Use a scoped account with the GitLab `api` scope for chat operations. Git-only tokens may support transfers without allowing identity checks or repository API access. A desktop environment variable is separate from the encrypted server account.

For example, ask either agent to inspect merge request 12 on origin and show failed pipeline jobs. The shared PR tool takes the project-local MR number (IID). The CI tool takes the pipeline ID as run and the job ID as job. Retrying a failed or canceled pipeline retries its failed jobs. Rerunning a successful branch pipeline starts a new pipeline on the matching ref. Job traces are truncated. Never put secrets in traces or comments.

Reviews use discussions, and comments use notes. Approval and change requests depend on GitLab permissions and feature availability. GitLab quick actions in submitted text are blocked. The merge tool checks approval rules, GitLab mergeability and a successful head pipeline on the exact source SHA. Missing or synthetic merge-result pipeline evidence cannot authorize a merge. A saved GitLab.com token stays bound to that host and never traverses the Gitea relay.

## Check saved access

Select **Test GitHub connection**, **Test GitLab connection** or **Test Gitea connection** in Settings. Leave the field blank for a token check or enter an owner/repository pair or clean clone URL on that server. This explicit action uses the saved credential even when automatic use is off. Nothing is written to the repository.

The token result comes from the authenticated user endpoint. Git read and write results come from upload-pack and receive-pack discovery. Public reads may be anonymous. An unavailable repository may be private, missing or outside the token scope. An unverified result can indicate missing API scope, a redirect, a network problem or an outdated relay. A read-only relay blocks writes. Allowed write access does not override branch rules or hooks. The API table probes read routes and estimates write permissions from repository roles and token scopes where available. Unverified means the provider cannot establish access without attempting a change.

## Optional LAN relay

When only the laptop can reach Gitea, run the companion on that laptop. It accepts mutual TLS on 127.0.0.1:18789 and forwards smart HTTP upload-pack discovery and fetch requests to the configured origin. Upgrade the companion with the server for credential checks. Its fixed diagnostics cover identity, Git discovery and repository permissions. The private forge endpoint accepts typed operations on the configured host. It rejects arbitrary API requests and forwards neither browser cookies nor ambient Git credentials. Add the explicit `-allow-push` flag to enable repository API writes and authenticated receive-pack discovery and upload (up to 256 MiB). Gitea validates write access.

1. Build `go build -o bin/git-relay ./cmd/git-relay`. Generate a dedicated private CA and separate server and client certificates with serverAuth and clientAuth usage. Include IP SAN 127.0.0.1 in the server certificate. Restrict key access. Keep the server private key on the laptop. Install the CA and client certificate and key in a root-only server directory. Renew before expiration.
2. Run `git-relay -gitea https://git.example.org -ca ca.pem -cert server.crt -key server.key` on the laptop. Keep the normal UI tunnel separate. Use a separate SSH identity limited to remote forwarding on this loopback port with no shell or other forwarding. Use `ssh -NT -o ExitOnForwardFailure=yes -R 127.0.0.1:18789:127.0.0.1:18789 relay@server`. Keep both running for the transfer.
3. Set `GIT_FLAGS="-gitea https://git.example.org -git-relay https://127.0.0.1:18789 -git-ca /etc/agentgate/tls/ca.pem"` on the server. Add this drop-in to agentgate-git@.service:

```ini
[Service]
LoadCredential=ca.pem:/etc/agentgate/tls/ca.pem
LoadCredential=ca.pem.crt:/etc/agentgate/tls/client.crt
LoadCredential=ca.pem.key:/etc/agentgate/tls/client.key
```

Reload units and restart the idle web process. Without systemd credentials the worker reads the CA path and its .crt and .key siblings. The checked-out origin stays the original Gitea URL. AgentGate also routes Gitea pull and push through this channel. Keep the laptop connected throughout the transfer. External Git clients need their own route and credentials.
