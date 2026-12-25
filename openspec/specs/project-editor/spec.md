# project-editor Specification

## Purpose

Let authorized users edit one registered project in a private browser tab without exposing other projects or the server account.

## Requirements

### Requirement: Authorized project editor
The server SHALL expose the optional editor only for authorized workspace registrations. Each editor SHALL use a separate isolated worker and a private browser origin.

#### Scenario: Open a project
- **WHEN** an owner or Developer opens an eligible workspace on an enabled server
- **THEN** a separate tab opens the selected directory with write access and no other project mounts

#### Scenario: Reject forbidden access
- **WHEN** a viewer or a user outside the workspace scope attempts to open it
- **THEN** the server denies the request without starting a worker

#### Scenario: Revoke access
- **WHEN** the session expires, the account loses access or the registration is removed
- **THEN** the gateway closes the editor and its connections

#### Scenario: No runtime
- **WHEN** the editor is absent
- **THEN** the workspace list hides the launch action.
