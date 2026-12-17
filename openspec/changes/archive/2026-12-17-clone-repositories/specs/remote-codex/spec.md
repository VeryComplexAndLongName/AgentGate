# Spec Delta

## ADDED Requirements

### Requirement: Chat input readiness
The composer SHALL offer inline ChatGPT sign-in when required, preserve drafts during login, show selection controls only for available models and keep choices visible inside the viewport.

#### Scenario: Signed-out composer
- **WHEN** the owner enters text without an active ChatGPT connection
- **THEN** the composer offers sign-in without a blank model selector and retains the draft

#### Scenario: Keyboard actions
- **WHEN** a signed-in owner presses Enter with a message
- **THEN** it sends once while Shift+Enter inserts a newline
