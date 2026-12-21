## Context
Both chat providers already use a turn-scoped MCP endpoint. Only the server decrypts saved accounts.

## Goals / Non-Goals
Support GitHub and Gitea through named workspace remotes. Exclude arbitrary HTTP, force merges and branch protection changes.

## Decisions
Use typed requests through the Git worker and mutual TLS relay to keep provider paths and authorization out of the model. Separate reads, configurable writes and mandatory one-time decisions. Recheck remote revisions after consent. Report inconclusive scopes honestly.

## Risks / Trade-offs
Provider policies vary. Fail closed on missing merge evidence or stale revisions. Only the provider can enforce atomic protection rules. Treat remote text as untrusted. Upgrade the relay alongside the server.
