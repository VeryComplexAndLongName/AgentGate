## ADDED Requirements

### Requirement: Developer role
Only the owner SHALL assign or revoke the Developer role. The default role for new non-owner accounts SHALL remain Viewer.

#### Scenario: Role change
- **WHEN** the owner changes a role
- **THEN** existing sessions expire and the account uses the new permissions after login
