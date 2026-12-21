## Context
GitHub supplies a merge receipt. Gitea can return HTTP 200 without a body.

## Goals / Non-Goals
Show accurate results in both chats. Keep the existing approval and merge rules.

## Decisions
Use the original PR number and a fresh Gitea read to verify the merged flag and commit. Omit absent metadata. Never replay a mutation on verification failure.

## Risks / Trade-offs
One extra read may fail after the provider has committed a change. Explicitly direct the agent to inspect the PR.
