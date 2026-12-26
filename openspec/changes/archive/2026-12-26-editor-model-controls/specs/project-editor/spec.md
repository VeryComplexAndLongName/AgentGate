## ADDED Requirements

### Requirement: Editor model selection
The extension SHALL offer DeepSeek and subscription Codex models and their supported reasoning levels. The service SHALL apply selections per turn and preserve the original agent and connection. The project connection SHALL use its default model.

#### Scenario: Model selection
- **WHEN** the user selects a model
- **THEN** the panel offers the supported levels and selects the model default

#### Scenario: Continue a conversation
- **WHEN** the user sends another message with a different supported effort
- **THEN** the turn uses the selected effort without changing the connection

#### Scenario: Private account
- **WHEN** a Developer selects Codex
- **THEN** the model list comes from that Developer's subscription
