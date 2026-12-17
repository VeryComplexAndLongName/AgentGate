# Proposal

## Why

Operators need to check which command line agents are installed and organize projects before trusting any agent with a shell.

## What Changes

- Establish a Go executable with a local React interface and a versioned REST API.
- Discover local CLIs and persist workspace registrations with a preferred agent.
- Add OpenSpec Workbench, Gitea verification and protected GitHub publication.

## Capabilities

### New Capabilities

- workspace-catalog: manage directories and inspect agent availability locally.

### Modified Capabilities

None.

## Impact

New repository, SQLite state and an embedded web build. No customer data, provider credentials or existing deployments are involved.
