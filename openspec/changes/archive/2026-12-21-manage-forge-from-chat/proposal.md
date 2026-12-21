## Why
Agents can transfer Git commits but need a safe way to finish work through repository APIs.

## What Changes
Share five turn-scoped tools across Codex and DeepSeek, report access per operation group and require owner decisions for sensitive mutations.

## Capabilities

### Modified Capabilities
- `workspace-git`: Manage PRs, reviews, CI, merges and branches through chat.
- `repository-clone`: Restrict API access through the private relay.
- `git-credentials`: Inspect access and configure routine operations.

## Impact
Go workers, private relay, credential settings, OpenAPI and chat adapters. No new external service.
