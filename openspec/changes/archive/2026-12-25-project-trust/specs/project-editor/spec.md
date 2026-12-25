## ADDED Requirements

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
