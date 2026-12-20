## ADDED Requirements

### Requirement: Editable Gitea origin
Only the owner SHALL be able to save a validated HTTP or HTTPS Gitea hostname and optional port or restore the deployment default. The selection SHALL persist and govern cloning and Git operations, including the private worker.

#### Scenario: Destination change
- **WHEN** the owner changes the hostname, scheme or port
- **THEN** the new origin takes effect without a restart and neither the previous token nor a relay pinned to a different origin is used

#### Scenario: Invalid or stale input
- **WHEN** an edit supplies a malformed host, a URL with credentials, a path, an invalid port or an obsolete previous origin
- **THEN** the effective server remains unchanged
