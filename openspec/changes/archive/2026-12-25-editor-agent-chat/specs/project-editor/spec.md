## ADDED Requirements

### Requirement: Opt-in editor conversations
The application SHALL provide an AgentGate extension for trusted editors opened with explicit agent access. An editor SHALL use only the launching user's permitted agents and project.

#### Scenario: Start or continue a conversation
- **WHEN** a user submits a prompt from the extension
- **THEN** AgentGate queues a normal chat for the workspace and displays the response in VS Code
- **AND** the owner can select Codex or DeepSeek while a Developer can select personal DeepSeek only

#### Scenario: Protect credentials and scope
- **WHEN** a project requests agent access
- **THEN** no stored provider credentials are exposed and only chats started in that editor session can be continued or interrupted
- **AND** ordinary, untrusted or revoked sessions cannot use the bridge
