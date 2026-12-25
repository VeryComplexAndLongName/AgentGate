## ADDED Requirements

### Requirement: DeepSeek editor defaults
The editor SHALL supply a supported model and reasoning effort for DeepSeek messages.

#### Scenario: Send from the extension
- **WHEN** a user starts or continues a DeepSeek chat from VS Code without model choices
- **THEN** the server submits the turn with the web chat defaults
