## Context

The server currently has a single active turn and stores the most recent status on each conversation. Cloning and Git writes share a server lock. The private deployment uses a single worker identity.

## Goals / Non-Goals

Provide a usable history and automatic admission for the existing owner. Preserve the current isolation boundary and avoid automatic replay. The full multi-user scheduler and SSH installer require separate identity and deployment work.

## Decisions

Persist one record per accepted turn in the same transaction as the user event. Record clone and Git changes separately. Start recording at upgrade and retain existing chats. Use a single FIFO worker with bounded admission, recheck resources before dispatch and stop only the intended task. Keep credentials outside task records. Use a compact page with status filters, cursor pagination and the existing server polling pattern.

## Risks / Trade-offs

Capacity estimates are approximate. Recheck periodically and show the reason for a delay. A restart interrupts pending work. A separate verified artifact supplies the deployment binary and service files. Keep the existing private setup and rollback paths.
