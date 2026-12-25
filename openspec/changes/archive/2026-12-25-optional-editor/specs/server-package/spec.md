## ADDED Requirements

### Requirement: Optional code-server
The Linux distribution SHALL provide an opt-in editor installation and separate administrator commands for adding and removing it on a chosen server. The base package SHALL exclude the editor runtime.

#### Scenario: Add the editor
- **WHEN** an administrator requests the editor
- **THEN** the target host downloads and verifies the pinned release and discards the temporary archive

#### Scenario: Remove the editor
- **WHEN** an administrator removes the managed editor
- **THEN** its workers stop and the removal preserves projects and AgentGate data.
