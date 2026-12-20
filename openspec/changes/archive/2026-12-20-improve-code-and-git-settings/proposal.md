# Proposal

## Why

Code samples are hard to scan and copying one block requires selecting text. Changing the trusted Gitea server currently requires editing service flags.

## What Changes

Highlight code and add a copy action per block. Let the owner edit the Gitea origin independently of credentials.

## Capabilities

### Modified Capabilities

- `remote-codex` gains syntax highlighting and block-level copy.
- `git-credentials` gains an editable server and port with exact credential binding.

## Impact

Updates the chat, settings UI, API contract, SQLite settings, Git worker messages and documentation. No credentials enter the repository.
