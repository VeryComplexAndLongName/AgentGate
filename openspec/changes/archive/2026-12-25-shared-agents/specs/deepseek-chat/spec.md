## MODIFIED Requirements

### Requirement: DeepSeek key
The owner SHALL manage the shared encrypted DeepSeek API key. Settings reads and agent processes SHALL NOT receive the persistent plaintext key.

#### Scenario: Key management
- **WHEN** the owner saves, replaces or deletes the key
- **THEN** subsequent DeepSeek tasks use the current setting and Git accounts are unaffected
