## Context
Both chat providers use turn-scoped tools with server-side authorization. GitLab has different endpoints and project identifiers.

## Goals / Non-Goals
Support GitLab.com via HTTPS. Keep existing origins and the Gitea-only relay isolated. Exclude arbitrary API routing.

## Decisions
Use the GitLab v4 API, encode the namespace and project as one path element, and address merge requests by project IID. Reuse approval policies and the worker's independent Git fetch. Migrate the credential constraint transactionally and retain existing encrypted blobs and policies.

## Risks / Trade-offs
Merge and approval states can be asynchronous. Block uncertain merges and verify results. Reject GitLab quick actions in agent-supplied descriptions and comments to prevent bypassing confirmation.
