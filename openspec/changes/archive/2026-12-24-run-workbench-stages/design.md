## Context

The assisted harness requires separate operator decisions. The Git stage has its own policy.

## Goals / Non-Goals

Allow Codex and DeepSeek to propose, review, implement and verify. Use native archiving and existing Git controls. Keep the provider keys and terminal access outside the isolated project.

## Decisions

Launch a short-lived Workbench server within a network namespace. Select a single stage and provider. Limit code edits to named files. Bind the preview to the owner, checkout and file contents. Recheck before writing. Retain the report in task history.

## Risks / Trade-offs

The operator selects a bounded text scope and reviews the proposed changes. The worker rejects stale previews and unsupported files.
