## MODIFIED Requirements

### Requirement: Default chat agent
The web composer and VS Code extension SHALL use the last explicitly selected available agent for new conversations, otherwise prefer DeepSeek when offered and preserve the original provider for existing chats.

#### Scenario: Switch agent
- **WHEN** a user starts a new conversation after choosing Codex in either interface
- **THEN** Codex is selected when available and the user may select DeepSeek before sending

#### Scenario: Continue a conversation
- **WHEN** a user reopens a chat
- **THEN** the original provider remains selected and switching requires a new chat
