# workflow-documentation Specification

## Purpose

Help readers run long tasks on a server and resume from another device.

## Requirements

### Requirement: Discoverable workflows
The public documentation SHALL introduce supported use cases before installation and provide a linked guide to the capabilities and limits of the shipped application.

#### Scenario: Remote development
- **WHEN** a reader evaluates a remote VM
- **THEN** the guide identifies browser, SSH, server, agent, provider and Git boundaries, explains permitted access and distinguishes separate OpenSpec tooling from built-in controls

#### Scenario: Feature lookup
- **WHEN** a reader looks up a task
- **THEN** the guide identifies the relevant role, prerequisites, controls and limitations, and labels prototype features separately from the release

### Requirement: Remote access recommendation

The README SHALL state the author's recommendation alongside the regional access warning.

#### Scenario: A reader considers bypassing regional restrictions

- **WHEN** a reader consults the remote access warning
- **THEN** it explicitly says the author does not recommend using a VM to bypass regional restrictions.
