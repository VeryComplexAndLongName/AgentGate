## ADDED Requirements

### Requirement: Shared chat preferences
The web composer SHALL share model and effort preferences with VS Code per user and agent. It SHALL preserve the saved conversation settings until explicitly changed.

#### Scenario: New chat
- **WHEN** a user opens a new web chat
- **THEN** the selected agent uses its last supported choices from either interface

#### Scenario: Change a choice
- **WHEN** a user chooses a model or effort in the web composer
- **THEN** the choice is saved for that agent and is available on reopening VS Code

#### Scenario: Missing options
- **WHEN** a stored option is unavailable
- **THEN** the composer uses a supported default without writing a preference
