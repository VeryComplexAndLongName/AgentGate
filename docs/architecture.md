# Architecture and milestones

The Go process serves embedded Vite assets and the HTTP API from one listener. React consumes the same contract available to local clients. One SQLite connection serializes catalog writes. The unique path key handles concurrent submissions and case differences on Windows. Directory symlinks are resolved before insertion.

## Current boundary

The catalog identifies each agent by a stable command name. A PATH match does not establish a subscription or a working login. The UI stores its color preference in browser storage. Workspace registrations survive a server restart. Forgetting a workspace deletes only its row.

## Next changes

1. Add operator bootstrap, secure sessions, device revocation and workspace grants before allowing remote access. Enforce server limits independently of UI choices.
2. Introduce a Codex App Server adapter over private stdio. Keep the provider login with the authorized user. Verify supported subscription flows before enabling them. Never silently fall back to metered API billing.
3. Persist thread IDs and an ordered event log. Support WebSocket replay, cancellation, approval requests and reconnects. Separate the browser lifetime from process ownership.
4. Add Claude Code through a supported integration with explicit permission handling. Check provider terms and supported login methods independently.
5. Apply process limits, idle shutdown and isolated working directories. Recheck filesystem boundaries before every run. Add audit, model selection, effort settings, Git diffs and MCP controls.

Remote deployment requires a separate reviewed change covering TLS, identities, secret storage, backup and rollback. No application deployment is part of this preview.
