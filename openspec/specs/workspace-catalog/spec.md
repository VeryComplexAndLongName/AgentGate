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

### Requirement: Live Workspace summary
The Workspace header SHALL show the visible workspace count, available and total agents, and the active task count for users with task access. The wide header SHALL be 124 CSS pixels tall with the summary centered and the illustration on the right.

#### Scenario: Visible tab
- **WHEN** the Workspace tab remains visible
- **THEN** the catalog refreshes 30 seconds after each completed read and active tasks refresh after four seconds

#### Scenario: Registration changes
- **WHEN** the user adds, forgets or clones a workspace
- **THEN** the catalog refreshes immediately after success

#### Scenario: Narrow header
- **WHEN** the header cannot fit all columns
- **THEN** the counts and actions remain readable without horizontal scrolling.

### Requirement: Workspace summary navigation
The summary SHALL provide keyboard-accessible links across each visible count and label.

#### Scenario: Open a summary entry
- **WHEN** a user activates a summary link
- **THEN** Workspaces opens the workspace list, Active tasks opens running tasks and Agents available opens the agent list

#### Scenario: Reload running tasks
- **WHEN** the user reloads the running tasks view
- **THEN** the Running filter remains selected.
