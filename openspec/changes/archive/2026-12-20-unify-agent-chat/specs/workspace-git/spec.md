## ADDED Requirements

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
