# workspace-catalog Specification

## Purpose

Let a local operator organize project folders and check agent installation before starting work.

## Requirements

### Requirement: Local catalog
The application SHALL serve an embedded Web UI and a versioned API on loopback and SHALL reject unknown hosts and cross-origin browser writes.

#### Scenario: An unrelated site attempts a write
- **WHEN** a request carries a foreign Origin
- **THEN** the API refuses it without changing registrations

### Requirement: Discover installed agents
The server SHALL report availability for Codex and Claude Code without launching them or reading credentials.

#### Scenario: Missing binary
- **WHEN** a CLI is absent from PATH
- **THEN** the UI reports that it is unavailable and still permits saving a preference

### Requirement: Workspace registration
The server SHALL persist existing absolute directories with a supported preferred agent, refuse duplicate canonical paths and forget registrations without altering files.

#### Scenario: Retain a project
- **WHEN** the server restarts with the same database
- **THEN** the registered directory and preferred agent are listed

#### Scenario: Forget a project
- **WHEN** the operator confirms removal
- **THEN** the registration disappears and files remain intact
