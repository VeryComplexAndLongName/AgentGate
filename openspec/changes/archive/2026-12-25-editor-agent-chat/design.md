## Context

The editor has a private home and a systemd control connection.

## Goals / Non-Goals

Reuse AgentGate chats and existing account policies. Keep authentication on the server.

## Decisions

Use a private worker channel and accept only scoped text, feed and cancellation requests. Keep the extension in the temporary home. Bind every chat to its launching session and revalidate the user before access.

## Risks / Trade-offs

Project scripts can submit paid requests during an enabled session. Require explicit consent and keep the standard launch separate.
