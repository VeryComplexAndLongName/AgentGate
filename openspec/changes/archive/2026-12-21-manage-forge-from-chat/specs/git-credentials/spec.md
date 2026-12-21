## ADDED Requirements

### Requirement: Repository permissions
The owner SHALL be able to check repository access by operation group and configure automatic routine writes separately per provider.

#### Scenario: Routine action
- **WHEN** the agent changes a PR, publishes a comment or requests a CI rerun
- **THEN** the service requires confirmation unless the owner enabled automatic use for that group

#### Scenario: Uncertain permissions
- **WHEN** a provider cannot attest write access without performing a change
- **THEN** settings distinguish unverified access from confirmed access
