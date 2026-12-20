# Proposal

## Why

Codex replies show Markdown punctuation in place of headings, lists and tables. This makes longer answers and code examples hard to scan. The fixed page width also wastes space on wide screens.

## What Changes

Render Markdown in chat messages as they arrive and when reopening a conversation. Keep the original text for copying. Fit the workbench to the browser window with small outer margins.

## Capabilities

### Modified Capabilities

- `remote-codex` gains a responsive workspace and formatted chat messages in the transcript shared with DeepSeek.

## Impact

The React client gains a Markdown parser, scoped styles and browser tests. Existing chat events and the storage format stay intact.
