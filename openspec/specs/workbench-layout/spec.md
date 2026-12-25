# workbench-layout Specification

## Purpose

Unify project work, server readiness and account controls in a responsive interface for the connected server.

## Requirements

### Requirement: Workspace navigation
The UI SHALL show the active server, a collapsible menu and workspace controls for chat, projects and tasks.

#### Scenario: Personal coding
- **WHEN** a Developer opens the workspace
- **THEN** only permitted projects and tasks are listed

### Requirement: Real readiness
The workbench SHALL distinguish measured server state from estimates and missing readings.

#### Scenario: Unavailable measurements
- **WHEN** the server cannot provide a reading
- **THEN** the UI reports that reading as unavailable

### Requirement: Project operations
The service SHALL check the registered checkout and require a matching branch and commit for isolated CLI operations.

#### Scenario: Missing tools
- **WHEN** the runtime is absent
- **THEN** the workbench hides project commands and offers the installation guide

#### Scenario: Changed branch
- **WHEN** the branch or commit changes before a confirmed operation
- **THEN** the worker refuses the operation

### Requirement: Administrative boundaries
The UI SHALL preserve the existing server and credential boundaries.

#### Scenario: Deployment
- **WHEN** a user prepares a server installation
- **THEN** the UI identifies the target and required checks before any privileged operation

### Requirement: Assisted plan previews
The owner SHALL be able to request a Workbench plan preview for an active change with Codex or DeepSeek. The service SHALL keep provider credentials outside the project, record the run and leave the checkout unchanged.

#### Scenario: Confirmed preview
- **WHEN** the owner confirms the current revision, change and agent
- **THEN** Workbench returns the proposed plan for review

#### Scenario: Unavailable provider
- **WHEN** the selected provider cannot complete the request
- **THEN** the task fails without switching providers

### Requirement: Codex planning messages
The service SHALL accept the Codex input message event during a planning turn and refuse tool execution.

#### Scenario: Ordinary input
- **WHEN** Codex reports the operator message before its answer
- **THEN** the preview continues to the answer

#### Scenario: Tool request
- **WHEN** Codex starts a command in planning mode
- **THEN** the service stops the turn and reports a failure

### Requirement: Assisted stages and review
AgentGate SHALL run selected Workbench stages with the chosen provider and require explicit owner approval for changes to the checkout.

#### Scenario: Applying a preview
- **WHEN** the owner approves a preview for an unchanged checkout
- **THEN** only reviewed files are written

#### Scenario: Stale preview
- **WHEN** the branch, revision or affected contents have changed
- **THEN** the worker refuses the write

### Requirement: Local attribution
New clones SHALL receive an initial repository-local identity.

#### Scenario: Existing author
- **WHEN** a checkout already has local author details
- **THEN** the service preserves them

### Requirement: Read-only stage reports
The repository page SHALL display a report without edits and leave the next stage available.

#### Scenario: Reopening a review
- **WHEN** a saved review contains no file changes
- **THEN** the operator sees the report and can prepare another stage

### Requirement: Automatic Verify tests
AgentGate SHALL run the selected Go package tests in isolation before agent review and retain the result with the stage.

#### Scenario: Successful package
- **WHEN** Verify selects Go files from one package with passing tests
- **THEN** the owner sees the package, duration and test output and can review changes only while the tested inputs are unchanged

#### Scenario: Unsuccessful package
- **WHEN** the tests cannot run, fail or time out
- **THEN** Verify reports the failure and offers no task approval

#### Scenario: Inspection only
- **WHEN** the selection contains no Go files
- **THEN** the report explicitly states that no tests ran

### Requirement: Run history spacing
The workbench SHALL inset task details and action controls from the horizontal edges of the history list.

#### Scenario: History on a narrow screen
- **WHEN** a user opens Run history on a phone
- **THEN** the text and action buttons have space on both sides and the page fits the viewport
