## MODIFIED Requirements

### Requirement: Private coding environment
Developers SHALL use private workspaces, individual ChatGPT connections for new Codex chats and shared DeepSeek. The service SHALL isolate their worker from the owner, other accounts and private server data.

#### Scenario: Missing prerequisites
- **WHEN** isolation or the selected connection is unavailable
- **THEN** the service refuses to start the task without falling back to other credentials or tools

#### Scenario: Private access
- **WHEN** a Developer tries to access someone else's conversation, workspace or credential
- **THEN** the service denies access
