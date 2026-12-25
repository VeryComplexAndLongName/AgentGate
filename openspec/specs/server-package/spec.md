# server-package Specification

## Purpose

Supply a verifiable Linux distribution for installing a private server.

## Requirements

### Requirement: Linux package
The project SHALL provide a versioned Linux amd64 package of the embedded server, service files and installation instructions.

#### Scenario: Prepare a VM
- **WHEN** an operator prepares a deployment
- **THEN** the package identifies the build, target, prerequisites and integrity checks and excludes credentials and private data

### Requirement: Optional code-server
The Linux distribution SHALL provide an opt-in editor installation and separate administrator commands for adding and removing it on a chosen server. The base package SHALL exclude the editor runtime.

#### Scenario: Add the editor
- **WHEN** an administrator requests the editor
- **THEN** the target host downloads and verifies the pinned release and discards the temporary archive

#### Scenario: Remove the editor
- **WHEN** an administrator removes the managed editor
- **THEN** its workers stop and the removal preserves projects and AgentGate data.
