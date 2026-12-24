# developer-queue Specification

## Purpose

Allow independent coding sessions with personal credentials and fair access to the shared worker.

## Requirements

### Requirement: Private coding environment
Developers SHALL use their own DeepSeek credentials and private workspaces. The service SHALL isolate their worker from the owner, other accounts and private server data.

#### Scenario: Missing prerequisites
- **WHEN** isolation or a user's own key is unavailable
- **THEN** the service refuses to start the task without falling back to owner credentials or tools

#### Scenario: Private access
- **WHEN** a Developer tries to access someone else's conversation, workspace or credential
- **THEN** the service denies access

### Requirement: Fair scheduling
The server SHALL rotate between accounts with queued turns, preserving submission order within each account.

#### Scenario: Two users
- **WHEN** one account has dispatched a turn and both accounts have pending work before the next dispatch
- **THEN** the second account gets a turn before the first account runs another task, subject to resource admission
