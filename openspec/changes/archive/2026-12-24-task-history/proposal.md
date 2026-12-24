## Why

The owner needs to see every launch across devices, even when multiple turns share a conversation. A long-running task or low host capacity should not force the owner to keep a browser open.

## What Changes

- Add a persistent Tasks view, server version and build, and collapsible navigation.
- Admit coding turns through a bounded resource-aware queue and allow safe cancellation.
- Package a checked Linux amd64 server for private installation.

## Capabilities

### New Capabilities

- `task-history`: Record and manage server tasks.
- `server-package`: Bundle the Linux service with release metadata and setup instructions.

### Modified Capabilities

- `remote-codex`: Expose queued turns in the conversation.
- `deepseek-chat`: Apply the same queue and cancellation rules to DeepSeek.

## Impact

SQLite, Go handlers, the OpenAPI contract, React, documentation, tests and Linux packaging. Existing owner and viewer permissions remain in effect.
