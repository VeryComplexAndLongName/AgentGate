# private-host Specification

## Purpose

Run personal development on a server with private access.

## Requirements

### Requirement: Private Linux deployment
The deployment SHALL keep the UI on loopback behind SSH and SHALL separate agent login credentials and the Git encryption key from the web service database.

#### Scenario: Worker activation
- **WHEN** AgentGate opens its private socket
- **THEN** the worker starts under a separate unprivileged user without access to the enrollment file or session database

#### Scenario: Remote operator
- **WHEN** the operator connects with local SSH forwarding
- **THEN** the same loopback URL is available on the client and authentication remains required
