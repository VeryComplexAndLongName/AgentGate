# Design

## Context

A personal Linux host is reachable over SSH. A browser and its network connection may disappear while an agent operates. The existing catalog holds absolute server paths.

## Goals / Non-Goals

Authenticate everyone. Let only the owner direct Codex. Keep the port private and support a local SSH forward. Public exposure, agent sharing, other providers and transparent replay after a host crash are outside this change.

## Decisions

- Gate first enrollment with a random local file. Hash passwords using PBKDF2 and store only session digests. Require same origin, host and a custom request header on writes.
- Exchange JSON lines with the official app-server. Check account type before each task and restrict the provider. The CLI handles sign-in. Never supply an API key.
- Use one active turn at a time. Launch each turn with a server-owned lifecycle and resume its stored Codex thread. Revalidate the canonical folder and configured root. Use workspace-write and explicit on-request approval. Reject unsupported server calls.
- Persist ordered events and use incremental polling. A reconnect reads the log. Interruptions at startup are recorded and never automatically retried.

## Risks / Trade-offs

Approval can broaden filesystem access. Run on a trusted host and keep provider state separate from server auth data. Disconnecting a laptop cannot answer pending approvals. Host downtime interrupts work.
