# Spec Delta

## MODIFIED Requirements

### Requirement: Remote synchronization
The owner SHALL be able to select or add a configured GitHub or Gitea remote and pull or push the current branch using saved credentials or temporary credentials.

#### Scenario: Divergent history
- **WHEN** a pull requires a merge or push requires force
- **THEN** the operation fails without overwriting either branch

#### Scenario: Destination confirmation
- **WHEN** the owner requests a push
- **THEN** the UI requires confirmation of the target and the worker validates the remote URL and branch
