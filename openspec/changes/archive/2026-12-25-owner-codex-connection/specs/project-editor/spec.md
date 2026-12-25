## ADDED Requirements

### Requirement: Owner Codex connection in VS Code
The owner SHALL be able to choose ChatGPT or an available project key for a new editor Codex conversation. The service SHALL preserve that route for the conversation and reject unauthorized choices.

#### Scenario: New owner conversation
- **WHEN** the owner starts a new VS Code Codex chat with a saved project key
- **THEN** ChatGPT is selected by default and the project key remains saved

#### Scenario: Explicit project connection
- **WHEN** the owner selects the project key
- **THEN** the server uses the project route or reports an error without switching to ChatGPT

#### Scenario: Developer access
- **WHEN** a Developer uses the editor
- **THEN** the project option is unavailable and the server rejects an attempt to select it
