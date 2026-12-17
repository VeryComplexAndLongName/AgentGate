# Design

## Context

The web process cannot write project files. Use the existing Git worker and trust boundary.

## Goals / Non-Goals

Provide status, working tree diff, selected whole-file commits, branch creation, remote selection and addition, fast-forward pulls and normal pushes. No conflict resolution, force updates or arbitrary commands.

## Decisions

Serialize Git operations against cloning, coding and removal. Revalidate checkout and expected branch and HEAD before writing. Run Git without shell interpolation, custom commands or credential helpers. Use explicit validated URLs and refspecs. Confirm the destination before push. Carry tokens only for the current network operation. Restrict LAN writes to authenticated smart HTTP when enabled.

## Risks / Trade-offs

Diverged branches need separate reconciliation. Only ordinary checkouts and simple repository configurations are supported. Network commands are time bounded. Users must review files and trust their repositories.
