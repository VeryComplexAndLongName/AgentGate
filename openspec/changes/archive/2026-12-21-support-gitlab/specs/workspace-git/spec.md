## MODIFIED Requirements

### Requirement: Remote synchronization
The owner SHALL be able to select or add a configured GitHub, GitLab.com or Gitea remote and pull or push the current branch using saved credentials or temporary credentials.

#### Scenario: Divergent history
- **WHEN** a pull requires a merge or push requires force
- **THEN** the operation fails without overwriting either branch

#### Scenario: Destination confirmation
- **WHEN** the owner requests a push
- **THEN** the UI requires confirmation of the target and the worker validates the remote URL and branch

### Requirement: Managed repository tools
Both agents SHALL use the matching enabled saved account for repository operations without receiving its token.

#### Scenario: Repository work
- **WHEN** the owner asks either agent to work on a configured GitHub, GitLab.com or Gitea remote
- **THEN** it can list, inspect, create, update and close PRs, inspect changes, comment, review, inspect and wait for CI, read logs, rerun jobs or workflows and manage branches

#### Scenario: Sensitive writes
- **WHEN** the agent requests approval of a review, merge or branch deletion
- **THEN** the server requires a separate owner decision and rechecks the target revision

#### Scenario: Merge safety
- **WHEN** the target is stale, conflicts exist, required review is missing or CI cannot be verified
- **THEN** the tool refuses the merge

#### Scenario: GitLab merge request
- **WHEN** either agent selects a GitLab.com remote
- **THEN** pull request operations use merge request IIDs, CI uses pipelines and jobs, and sensitive writes retain the same owner approval requirements
