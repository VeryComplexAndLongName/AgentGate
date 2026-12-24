# Device synchronization

## Purpose

Keep server state available to the same operator across desktop and mobile browsers.

## ADDED Requirements

### Requirement: Shared server state
The visible client SHALL refresh the authorized server catalog, clone status and user list without a manual page reload. Independent owner sessions SHALL read the same conversations, task status and pending decisions.

#### Scenario: Another device changes a workspace
- **WHEN** the owner adds or forgets a workspace on another device
- **THEN** the visible catalog and chat workspace selection reflect the change without losing a local draft in an unaffected conversation

#### Scenario: Mobile handoff
- **WHEN** an owner starts a turn on a laptop and signs in to the same server on a phone
- **THEN** the phone can inspect the same events and answer a pending request, and the laptop can read the resulting status and reply

#### Scenario: Owner administration
- **WHEN** a viewer signs in on another device
- **THEN** the viewer can read the catalog but cannot manage users, access conversations or control a task
