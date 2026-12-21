## Why
Teams using GitLab need the same managed Git and chat workflows as GitHub and Gitea.

## What Changes
Add GitLab.com as a dedicated trusted origin, including subgroups, encrypted settings, connection checks, merge requests and CI.

## Capabilities

### Modified Capabilities
- `git-credentials`: Manage and check the GitLab account.
- `repository-clone`: Support GitLab project paths.
- `workspace-git`: Provide GitLab repository operations to both agents.

## Impact
SQLite credential constraint, Go API and worker, React settings and cloning, documentation and tests.
