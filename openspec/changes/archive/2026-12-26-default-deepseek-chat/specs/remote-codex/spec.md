## ADDED Requirements

### Requirement: Default chat agent
The web composer and VS Code extension SHALL select DeepSeek for new conversations when offered and preserve the original provider for existing chats.

#### Scenario: Switch agent
- **WHEN** a user starts a new conversation after using Codex
- **THEN** DeepSeek is selected if offered and the user may select Codex before sending

#### Scenario: Continue a conversation
- **WHEN** a user reopens a chat
- **THEN** the original provider remains selected and switching requires a new chat
