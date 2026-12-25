## MODIFIED Requirements

### Requirement: Subscription only
The service SHALL check the Codex account before starting work and use only a registered, revalidated workspace. Each Developer SHALL use their own ChatGPT sign-in for new Codex conversations. The owner may manage a project API key.

#### Scenario: Wrong billing mode
- **WHEN** a personal Codex worker reports API key authentication
- **THEN** no inference request is sent

#### Scenario: Personal sign-in
- **WHEN** a Developer connects ChatGPT in Agents
- **THEN** new Codex chats from the browser and VS Code use that Developer's profile

#### Scenario: Shared project
- **WHEN** a user continues an existing project API conversation
- **THEN** it retains its original billing mode
