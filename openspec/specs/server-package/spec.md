# server-package Specification

## Purpose

Supply a verifiable Linux distribution for installing a private server.

## Requirements

### Requirement: Linux package
The project SHALL provide a versioned Linux amd64 package of the embedded server, service files and installation instructions.

#### Scenario: Prepare a VM
- **WHEN** an operator prepares a deployment
- **THEN** the package identifies the build, target, prerequisites and integrity checks and excludes credentials and private data
