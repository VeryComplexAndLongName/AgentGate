## ADDED Requirements

### Requirement: Visible response streaming
The DeepSeek adapter SHALL deliver visible answer fragments as available, reconcile committed ACP messages and omit private thinking.

#### Scenario: Delayed ACP message
- **WHEN** the provider streams text before a complete ACP block
- **THEN** the chat renders progress and retains a single copy after reload

#### Scenario: Tools and plans
- **WHEN** ACP reports a command, file edit or plan
- **THEN** the transcript identifies the activity and preserves the supplied result
