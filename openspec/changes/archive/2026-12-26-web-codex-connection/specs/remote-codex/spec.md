## ADDED Requirements

### Requirement: Owner Codex connection in web chat
The service SHALL default new Codex conversations to ChatGPT and require an explicit owner selection for project billing. Existing conversations SHALL retain their original route.

#### Scenario: Saved project key
- **WHEN** the owner starts a new web chat with a saved key
- **THEN** ChatGPT is selected and the key remains saved

#### Scenario: Explicit project choice
- **WHEN** the owner selects the project connection before the first message
- **THEN** the server uses that route or reports an error without switching connections

#### Scenario: Personal accounts
- **WHEN** a Developer starts a new Codex chat
- **THEN** the project option is unavailable and the server rejects an attempt to select it
