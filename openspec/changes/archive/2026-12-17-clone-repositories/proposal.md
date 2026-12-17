# Proposal

## Why

Owners currently need a shell to populate server workspaces. A personal Gitea may only be reachable from the laptop.

## What Changes

Allow the owner to clone from GitHub or a configured Gitea in the web client. Add a private Git read relay option for LAN-only Gitea and isolate Linux Git operations from the web process.

Also fix the reported empty model picker, sign-in state and keyboard submission in the chat opened from a workspace.

## Capabilities

### New Capabilities

- repository-clone: create a server workspace from an allowed Git source.

### Modified Capabilities

- remote-codex: usable composer with inline sign-in and keyboard actions.

## Impact

Go API, Git worker, optional laptop relay, UI, tests and Linux operations.
