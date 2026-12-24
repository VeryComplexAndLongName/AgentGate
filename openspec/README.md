# Specification workflow

This is a repository-local OpenSpec project. Install locked tooling with `npm ci`. Run `npm run diagnose` to inspect the workspace and `npm run workbench` to open OpenSpec Workbench for this checkout. Use the printed local URL. This tool is separate from the AgentGate application.

The assisted harness in agent-harness.json uses codex-cli-acp. Install codex-acp and authenticate the CLI separately before launching a harness stage. Review the permissions and budget first. For delegated Codex reviews, follow AGENTS.md and use the per-change review setting. Catalog access and ordinary builds require no AI account. See the [remote development workflow](../docs/workflows.md#develop-from-an-openspec-change) for using the same checkout with AgentGate.

1. Run `npx openspec new change <name>`. Write the proposal, design, delta specifications and tasks in English. Use `npx openspec status --change <name>` to inspect progress.
2. Validate with `npx openspec validate <name> --strict`. Work through the tasks and run the checks in CONTRIBUTING.md.
3. Review the deltas against openspec/specs. Sync accepted requirements and archive the completed change using OpenSpec. Validate the entire tree with `npm run specs`. Include the archive in Gitea main before publication.

Keep proposals for future features separate from the accepted catalog requirements.
