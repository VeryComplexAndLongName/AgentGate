# Proposal

## Why

DeepSeek can return an entire message in one ACP update. Commands, files and plans are hard to distinguish. Agent shells cannot use the saved Git accounts or the private relay.

## What Changes

- Normalize provider events, show tool progress, plans, file changes and command results in both themes and on narrow screens.
- Observe visible DeepSeek text in the existing stream and reconcile it with ACP.
- Offer both providers a scoped Git tool using the current checkout, explicit owner decisions and saved provider credentials.

## Capabilities

### Modified Capabilities

- `deepseek-chat` - stream and normalize DeepSeek activity.
- `remote-codex` - share the event model and transcript.
- `workspace-git` - support owner-controlled transfers during chat.

## Impact

Go provider adapters, chat API, Git worker, browser, operator docs and tests. Existing session bindings remain valid.
