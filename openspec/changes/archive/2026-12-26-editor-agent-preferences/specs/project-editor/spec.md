## ADDED Requirements

### Requirement: Editor agent preferences
The service SHALL persist explicit model and effort selections per account and agent across editor sessions. The panel SHALL restore only currently supported choices without changing the connection.

#### Scenario: Reopen the editor
- **WHEN** a user opens a new VS Code session
- **THEN** each agent restores its last supported selection

#### Scenario: Unavailable choice
- **WHEN** the saved choice is unavailable
- **THEN** the panel uses the available default for the missing setting
