## Context

The server persists workspaces, chats and events. Pending decisions and the current clone live in memory. The conversation list and event feeds already poll.

## Goals / Non-Goals

Refresh visible views without reloading drafts or opening extra sessions. Preserve existing owner and viewer authorization. No new roles or background task queue.

## Decisions

Use existing read endpoints on visible pages and refresh on return to a tab. Serialize periodic reads and discard stale responses after a newer manual refresh. Keep pending decisions in the server and verify cross-session behavior using separate cookies.

## Risks / Trade-offs

Polling adds read traffic. Pause periodic reads when a tab is hidden and stop timers when a view closes. Server-side checks remain authoritative for conflicting actions.
