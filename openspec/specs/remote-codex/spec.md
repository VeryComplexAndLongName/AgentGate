# remote-codex Specification

## Purpose

Operate Codex on a server repository from a browser and keep the work alive when the client goes offline.

## Requirements

### Requirement: Subscription only
The service SHALL check the Codex account before starting work, require ChatGPT sign-in and use only a registered, revalidated Codex workspace.

#### Scenario: Wrong billing mode
- **WHEN** Codex reports API key authentication
- **THEN** no inference request is sent

### Requirement: Durable conversations
The owner SHALL be able to start and resume conversations, select model and effort, see incremental text and tool activity, respond to approval requests and interrupt an active turn.

#### Scenario: Client goes offline
- **WHEN** the client disconnects during a turn
- **THEN** the server continues handling agent events and the owner can retrieve the result after signing in again

#### Scenario: Server restarts
- **WHEN** a turn was still active during a restart
- **THEN** the service records an interruption and keeps the previous conversation without replaying the prompt

#### Scenario: Permission requested
- **WHEN** the CLI asks for a command or file approval
- **THEN** the request remains pending until explicitly decided or withdrawn
