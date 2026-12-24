## Context

The prototype uses synthetic servers and state. The embedded application serves one private origin with a single authenticated session.

## Decisions

Use the real chat and task components in the workspace view. Keep server connections separate. Read Linux metrics from the server. Show missing measurements explicitly. Keep privileged operations within the administrator's existing deployment channel. The wizard prepares an SSH plan and stores connection metadata locally. Project actions require a fixed runtime and an isolated worker.

## Risks

Projects may contain hostile files. Avoid executing repository commands or reading unrestricted paths for diagnostics. Keep private information out of the viewer and developer interfaces.
