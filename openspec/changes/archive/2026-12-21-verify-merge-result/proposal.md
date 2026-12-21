## Why
A successful Gitea merge can have an empty response, which appeared as a failed merge in chat.

## What Changes
Verify the result by reading the PR after a Gitea merge. Omit absent response fields for other writes.

## Capabilities

### Modified Capabilities
- `workspace-git`: Distinguish confirmed merges from accepted but unverified operations.

## Impact
Private worker and relay responses. No public API change.
