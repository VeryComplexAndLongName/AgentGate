# AgentGate Workbench

Read CONTRIBUTING.md, SECURITY.md and openspec/README.md before editing. Work from Gitea main in a separate worktree with one OpenSpec change. Keep the Go server and React UI in this repository. Update api/openapi.yaml when changing the API.

For UI changes, debug the affected workflow in a local browser against a disposable test instance before deployment whenever possible. Exercise relevant empty states, errors and reloads. If a local run is blocked, explain why and use an isolated test environment. Verify the deployed workflow separately.

Run npm ci, npm run check and npm run test:ui. Review the diff, wait for the Gitea gate, sync the specs and archive completed changes. Fetch and check current main before merging. Publish checked Gitea main only. Do not develop or run CI on the GitHub mirror.

Keep local-only defaults. Never commit tokens, database files, local paths from a real deployment or provider credentials. Use small keyboard-accessible buttons with a tooltip and accessible name for icon actions. Follow OpenSpec Workbench Homepage styling with local assets and both themes.

## Codex review

The project owner delegates review of current and future changes to Codex.
Check the diff against the current target branch, verify the relevant checks
and record the findings and decision in the PR as a Codex review. Do not ask
the owner for routine review or merge confirmation. Never report an agent
review as a human review. Respect CI, branch protections, separate approval
requirements and any later instructions.

When using OpenSpec Workbench, select Codex for review and set
`reviewGate.mode` to `agent-sufficient` in the individual change's
`openspec/changes/<id>/harness.json`. Preserve the other settings. The
global configuration only accepts `human-required`. If a protected branch
requires a human reviewer, report that specific blocker.
