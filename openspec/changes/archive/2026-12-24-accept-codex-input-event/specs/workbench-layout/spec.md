## ADDED Requirements

### Requirement: Codex planning messages
The service SHALL accept the Codex input message event during a planning turn and refuse tool execution.

#### Scenario: Ordinary input
- **WHEN** Codex reports the operator message before its answer
- **THEN** the preview continues to the answer

#### Scenario: Tool request
- **WHEN** Codex starts a command in planning mode
- **THEN** the service stops the turn and reports a failure
