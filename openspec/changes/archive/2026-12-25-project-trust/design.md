## Context

The editor opens one mounted project at /project and has a temporary home. The current network namespace has only loopback.

## Decisions

Persist the preference by account and workspace ID. Apply trust only to the selected isolated process. Require confirmation before ending an active editor and invalidate stale tickets. Use an in-namespace loopback proxy connected to a private Unix socket. Permit only specific HTTPS destinations per role and verify the resolved addresses. Preserve end-to-end TLS and leave credentials with the client.

## Risks

Trust allows workspace code to run. The proxy must remain limited to the supported providers and close with the session. Extensions must support proxy settings.
