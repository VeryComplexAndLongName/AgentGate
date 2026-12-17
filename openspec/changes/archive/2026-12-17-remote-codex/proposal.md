# Proposal

## Why

The workspace catalog cannot run code. A developer needs to start a coding task on a server from a laptop, leave the network and reconnect to the same conversation.

## What Changes

- Require local operator enrollment and authenticated browser sessions. Allow the owner to administer read-only viewers.
- Run a ChatGPT-authenticated Codex App Server in a selected server directory. Persist messages, activity and pending approval state independently of browsers.
- Add a responsive chat, model and reasoning selection, cancellation and reconnection.

## Capabilities

### New Capabilities

- remote-codex: owner-only coding sessions with durable progress.
- operator-access: enrollment, sessions and managed viewers.

### Modified Capabilities

None. The catalog retains its loopback boundary.

## Impact

Additive SQLite migration, protected endpoints, companion systemd configuration, UI and tests. No paid API configuration or shared subscription access.
