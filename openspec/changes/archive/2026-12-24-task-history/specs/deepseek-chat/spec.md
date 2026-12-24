## ADDED Requirements

### Requirement: Deferred DeepSeek execution
The service SHALL defer inference until admission and verify the configured credential before dispatch.

#### Scenario: Key removed while waiting
- **WHEN** a queued turn reaches dispatch with no usable key
- **THEN** the turn fails without sending a paid request
