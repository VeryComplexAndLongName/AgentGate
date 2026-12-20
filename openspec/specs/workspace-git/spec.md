# workspace-git Specification

## Purpose

Review and synchronize a registered server repository without a shell.

## Requirements

### Requirement: Review and commit
Only the owner SHALL inspect repository state, create a branch, switch between local branches on a clean tree, review a file diff and commit selected whole files using explicit author details.

#### Scenario: Selected commit
- **WHEN** another file is already staged and the owner selects only a new file
- **THEN** only the selected file is committed and unrelated work remains intact

#### Scenario: Concurrent modification
- **WHEN** the current branch or revision changed or a coding job is active
- **THEN** a write based on stale state is refused

### Requirement: Remote synchronization
The owner SHALL be able to select or add a configured GitHub or Gitea remote and pull or push the current branch using saved credentials or temporary credentials.

#### Scenario: Divergent history
- **WHEN** a pull requires a merge or push requires force
- **THEN** the operation fails without overwriting either branch

#### Scenario: Destination confirmation
- **WHEN** the owner requests a push
- **THEN** the UI requires confirmation of the target and the worker validates the remote URL and branch

### Requirement: Managed agent synchronization
Codex and DeepSeek SHALL be able to request checks, fast-forward pulls and non-forced pushes on a configured workspace remote without receiving the provider token.

#### Scenario: Authorized sync
- **WHEN** the owner approves a named transfer on the displayed branch and revision
- **THEN** the server revalidates the target and uses only the matching automatically enabled saved account

#### Scenario: Refused transfer
- **WHEN** a request is outside the turn, denied, stale or lacks an enabled matching credential
- **THEN** the tool cannot perform that transfer

#### Scenario: Credential isolation
- **WHEN** a managed Git command executes
- **THEN** the persistent credential stays outside the agent, Git subprocess arguments, environment and transcript
