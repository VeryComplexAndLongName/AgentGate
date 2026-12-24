## ADDED Requirements

### Requirement: Assisted plan previews
The owner SHALL be able to request a Workbench plan preview for an active change with Codex or DeepSeek. The service SHALL keep provider credentials outside the project, record the run and leave the checkout unchanged.

#### Scenario: Confirmed preview
- **WHEN** the owner confirms the current revision, change and agent
- **THEN** Workbench returns the proposed plan for review

#### Scenario: Unavailable provider
- **WHEN** the selected provider cannot complete the request
- **THEN** the task fails without switching providers
