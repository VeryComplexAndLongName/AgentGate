# Proposal

## Why

Repeatedly entering access tokens interrupts remote development and increases how often a secret is copied.

## What Changes

Allow the owner to save, copy, replace, pause and remove GitHub and Gitea credentials. Apply the matching credentials automatically for clone, pull and push without exposing stored tokens during routine use.

## Capabilities

### New Capabilities

- git-credentials: owner-managed, origin-bound persistent credentials.

### Modified Capabilities

- workspace-git: allow synchronization with saved credentials.

## Impact

SQLite schema, private encryption key, owner REST endpoints, settings and Git dialogs, tests and Linux configuration.
