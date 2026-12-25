## Context

The owner projects are writable by agworker. Developer projects are private to the AgentGate account. The browser uses a private loopback tunnel.

## Decisions

Use socket-activated workers with the appropriate service identity and a separate Bubblewrap namespace for each project session. Proxy the editor via a dedicated loopback browser origin through the same SSH service. Exchange a short-lived single-use launch grant for an HttpOnly cookie. Check authorization throughout the session. Use a pinned standalone Linux download and remove temporary files on completion. Keep administrative installation in the existing SSH workflow.

## Risks

The editor requires a second local address, sufficient resources and Linux user namespaces. Keep the editor isolated from host tools, credentials and other projects. Warn users before stopping sessions.
