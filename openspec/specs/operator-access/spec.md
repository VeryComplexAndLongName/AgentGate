# operator-access Specification

## Purpose

Protect the server catalog, credentials and personal coding sessions from other users.

## Requirements

### Requirement: Owner enrollment and revocable access
AgentGate SHALL require an initial local secret to enroll the sole owner and SHALL protect the catalog with expiring, revocable sessions.

#### Scenario: Another browser tries to enroll
- **WHEN** an owner already exists
- **THEN** a second enrollment is refused

#### Scenario: View-only access
- **WHEN** the owner adds a viewer
- **THEN** the viewer can inspect the catalog but cannot manage users, change registrations, access chat or use the owner's subscription

#### Scenario: Revoke access
- **WHEN** the owner disables a viewer or resets their password
- **THEN** the viewer's previous sessions stop working

### Requirement: Developer role
Only the owner SHALL assign or revoke the Developer role. The default role for new non-owner accounts SHALL remain Viewer.

#### Scenario: Role change
- **WHEN** the owner changes a role
- **THEN** existing sessions expire and the account uses the new permissions after login
