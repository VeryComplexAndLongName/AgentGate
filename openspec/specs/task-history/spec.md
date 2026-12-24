# task-history Specification

## Purpose

Let the owner inspect and control individual launches from any signed-in device.

## Requirements

### Requirement: Durable task list
The service SHALL expose a paginated, owner-only history of accepted coding turns, clones and Git changes with task identity, owner, project, operation, relevant parameters, timestamps and status.

#### Scenario: Repeated turns
- **WHEN** the owner sends another message in an existing conversation
- **THEN** a separate launch appears with its own status and link to that conversation

#### Scenario: Existing conversations
- **WHEN** an existing database is upgraded
- **THEN** prior chats remain available and task history starts with the next accepted launch

#### Scenario: Privacy
- **WHEN** the client requests task history
- **THEN** the service excludes credentials, raw prompts and command output, and denies viewer access

### Requirement: Admission and cancellation
The service SHALL queue accepted coding turns when the worker is busy or resources are insufficient and recheck capacity before launch.

#### Scenario: Deferred launch
- **WHEN** capacity becomes available
- **THEN** the server starts eligible work in queue order without another browser request

#### Scenario: Stop a launch
- **WHEN** the owner stops a queued or running turn
- **THEN** only that launch is canceled and stale requests cannot interrupt a later turn

#### Scenario: Stop all
- **WHEN** the owner confirms a set of active and queued coding task IDs
- **THEN** the server targets only those IDs and does not launch a canceled turn while processing the request

#### Scenario: Restart
- **WHEN** the server restarts
- **THEN** unfinished tasks are marked interrupted without replay

### Requirement: Server identity
The service SHALL display its version and build identifier and provide them in the health response.

#### Scenario: Identify a deployment
- **WHEN** a user opens the application
- **THEN** the displayed identity matches the responding server
