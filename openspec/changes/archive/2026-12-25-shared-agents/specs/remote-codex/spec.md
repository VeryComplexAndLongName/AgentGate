## MODIFIED Requirements

### Requirement: Subscription only
The service SHALL check the Codex account before starting work and use only a registered, revalidated workspace. Only the owner may use the personal subscription. The owner SHALL manage a project API key for shared Codex.

#### Scenario: Wrong billing mode
- **WHEN** the personal Codex worker reports API key authentication
- **THEN** no inference request is sent

#### Scenario: Shared project
- **WHEN** a Developer selects Codex
- **THEN** the isolated worker uses the project API broker without receiving a persistent key
