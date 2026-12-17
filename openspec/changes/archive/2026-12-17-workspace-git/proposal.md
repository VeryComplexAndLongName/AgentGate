# Proposal

## Why

Owners can clone server projects but cannot review, commit, pull or push their changes from the browser.

## What Changes

Add an owner-only Git dialog to workspaces and chat, private worker operations and authenticated smart HTTP push via the optional LAN relay.

## Capabilities

### New Capabilities

- workspace-git: inspect a checkout, select files, commit and synchronize the current branch.

### Modified Capabilities

- repository-clone: permit explicitly enabled, authenticated receive-pack in the Git relay.

## Impact

Go API and worker, React, optional relay executable, tests and documentation.
