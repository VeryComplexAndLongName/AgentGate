## ADDED Requirements

### Requirement: Queued coding turns
The composer SHALL indicate a queued turn and permit cancellation before dispatch.

#### Scenario: Worker is occupied
- **WHEN** another conversation is running
- **THEN** an eligible independent turn waits for admission and remains visible across sessions
