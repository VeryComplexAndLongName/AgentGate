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

### Requirement: Project trust preference
The application SHALL default the editor trust checkbox to enabled and persist changes per user and registered workspace.

#### Scenario: Reopen a project
- **WHEN** a user opens a new editor instance
- **THEN** the instance uses the user's saved preference for this workspace only

#### Scenario: Change trust during an active session
- **WHEN** a user changes the preference for an open editor
- **THEN** the UI requests confirmation before closing the affected sessions and invalidates outstanding grants with the old preference

### Requirement: Provider connections
The editor SHALL retain its private network namespace and expose a loopback proxy for approved HTTPS provider destinations.

#### Scenario: Provider API access
- **WHEN** a client uses the proxy
- **THEN** the owner can reach the OpenAI and DeepSeek endpoints and a Developer can reach DeepSeek

#### Scenario: Other destinations
- **WHEN** a client requests another host, a non-public address or a non-HTTPS port
- **THEN** the proxy rejects it without forwarding credentials or opening a connection.

### Requirement: Opt-in editor conversations
The application SHALL provide an AgentGate extension for trusted editors opened with explicit agent access. An editor SHALL use only the launching user's permitted agents and project.

#### Scenario: Start or continue a conversation
- **WHEN** a user submits a prompt from the extension
- **THEN** AgentGate queues a normal chat for the workspace and displays the response in VS Code
- **AND** the owner can select Codex or DeepSeek and a Developer can select either shared agent

#### Scenario: Protect credentials and scope
- **WHEN** a project requests agent access
- **THEN** no stored provider credentials are exposed and only chats started in that editor session can be continued or interrupted
- **AND** ordinary, untrusted or revoked sessions cannot use the bridge

### Requirement: DeepSeek editor defaults
The editor SHALL supply a supported model and reasoning effort for DeepSeek messages.

#### Scenario: Send from the extension
- **WHEN** a user starts or continues a DeepSeek chat from VS Code without model choices
- **THEN** the server submits the turn with the web chat defaults

### Requirement: Owner Codex connection in VS Code
The owner SHALL be able to choose ChatGPT or an available project key for a new editor Codex conversation. The service SHALL preserve that route for the conversation and reject unauthorized choices.

#### Scenario: New owner conversation
- **WHEN** the owner starts a new VS Code Codex chat with a saved project key
- **THEN** ChatGPT is selected by default and the project key remains saved

#### Scenario: Explicit project connection
- **WHEN** the owner selects the project key
- **THEN** the server uses the project route or reports an error without switching to ChatGPT

#### Scenario: Developer access
- **WHEN** a Developer uses the editor
- **THEN** the project option is unavailable and the server rejects an attempt to select it

### Requirement: Editor model selection
The extension SHALL offer DeepSeek and subscription Codex models and their supported reasoning levels. The service SHALL apply selections per turn and preserve the original agent and connection. The project connection SHALL use its default model.

#### Scenario: Model selection
- **WHEN** the user selects a model
- **THEN** the panel offers the supported levels and selects the model default

#### Scenario: Continue a conversation
- **WHEN** the user sends another message with a different supported effort
- **THEN** the turn uses the selected effort without changing the connection

#### Scenario: Private account
- **WHEN** a Developer selects Codex
- **THEN** the model list comes from that Developer's subscription

### Requirement: Editor agent preferences
The service SHALL persist explicit model and effort selections per account and agent across editor sessions. The panel SHALL restore only currently supported choices without changing the connection.

#### Scenario: Reopen the editor
- **WHEN** a user opens a new VS Code session
- **THEN** each agent restores its last supported selection

#### Scenario: Unavailable choice
- **WHEN** the saved choice is unavailable
- **THEN** the panel uses the available default for the missing setting
