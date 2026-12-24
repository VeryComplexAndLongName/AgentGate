## Context

The Workbench CLI resolves ACP agents by executable name. The owner already has provider connections.

## Goals / Non-Goals

Run an assisted plan update without granting the project access to server credentials. Automatic application, commits and merges are outside this change.

## Decisions

Use a one-run ACP adapter with a fixed provider and a bounded planning context. Keep the checkout read-only. Use the local Git identity for Workbench metadata. Record the provider and change in task history.

## Risks / Trade-offs

The operator reviews the proposed text before making edits. Missing credentials and timeouts must fail visibly.
