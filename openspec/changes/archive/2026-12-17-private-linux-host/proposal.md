# Proposal

## Why

Run personal remote development on a headless server without exposing a public application port.

## What Changes

Supply systemd units with independent identities and an SSH access runbook.

## Capabilities

### New Capabilities

- private-host: isolate provider processes and restrict network access to the UI.

### Modified Capabilities

None.

## Impact

Linux operations only. No listener or TLS changes to other applications.
