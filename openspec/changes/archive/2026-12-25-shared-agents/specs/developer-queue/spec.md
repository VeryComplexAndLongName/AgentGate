## MODIFIED Requirements

### Requirement: Private coding environment
Developers SHALL use private workspaces and owner-managed provider connections. The service SHALL isolate their worker from the owner, other accounts and private server data.

#### Scenario: Missing prerequisites
- **WHEN** isolation or the selected shared key is unavailable
- **THEN** the service refuses to start the task without falling back to personal credentials or tools

#### Scenario: Private access
- **WHEN** a Developer tries to access someone else's conversation, workspace or credential
- **THEN** the service denies access
