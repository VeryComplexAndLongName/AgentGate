# Proposal

## Why

The owner needs a second coding agent in the same remote workspaces with its own billing and credentials.

## What Changes

- Choose DeepSeek in a new chat and keep each conversation bound to one provider.
- Store and manage a separate encrypted DeepSeek API key in Settings.
- Run the official dsh ACP profile on the server. Keep Codex on ChatGPT.

## Capabilities

### New Capabilities

- `deepseek-chat` covers the private key, coding worker and chat lifecycle.

### Modified Capabilities

None.

## Impact

Go API, chat and settings, SQLite, Linux worker and operations documentation. DeepSeek usage can incur charges. No live paid requests in automated verification.
