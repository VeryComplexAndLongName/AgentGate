## ADDED Requirements

### Requirement: Managed repository tools
Both agents SHALL use the matching enabled saved account for repository operations without receiving its token.

#### Scenario: Repository work
- **WHEN** the owner asks either agent to work on a configured GitHub or Gitea remote
- **THEN** it can list, inspect, create, update and close PRs, inspect changes, comment, review, inspect and wait for CI, read logs, rerun jobs or workflows and manage branches

#### Scenario: Sensitive writes
- **WHEN** the agent requests approval of a review, merge or branch deletion
- **THEN** the server requires a separate owner decision and rechecks the target revision

#### Scenario: Merge safety
- **WHEN** the target is stale, conflicts exist, required review is missing or CI cannot be verified
- **THEN** the tool refuses the merge
