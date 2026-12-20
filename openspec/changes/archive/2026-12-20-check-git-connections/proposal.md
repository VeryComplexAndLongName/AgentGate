## Why

Owners cannot tell whether a saved credential works until a clone or sync fails. They need a safe way to distinguish authentication from repository access.

## What Changes

- Add owner-only connection checks for saved GitHub and Gitea accounts, with an optional repository.
- Report token, read and write results separately without modifying a repository.
- Support checks over the private Gitea relay.

## Capabilities

### Modified Capabilities

- `git-credentials` - explicit checks in Settings and the API.
- `repository-clone` - allow one constrained diagnostic on the relay.

## Impact

Go API, Git worker and relay, React Settings, tests, OpenAPI and operator guide. Redeploy the relay for LAN checks. No schema change.
