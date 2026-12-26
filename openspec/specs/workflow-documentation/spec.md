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

### Requirement: A concise overview links to details

The README SHALL open with a short list of benefits linked to their explanations before installation.

#### Scenario: A reader scans the introduction

- **WHEN** a reader opens the README
- **THEN** the overview identifies self-hosting, device switching, agent selection, task tracking and Git review and links to the corresponding guides.

### Requirement: Agent connections and editor preferences

The workflow guide SHALL explain the account and project boundaries for web chat and the optional VS Code editor.

#### Scenario: A developer starts a new chat

- **WHEN** a developer moves between the editor and web chat
- **THEN** the guide describes shared DeepSeek, personal ChatGPT, the last agent and per-agent model and effort settings
- **AND** it distinguishes those settings from repository trust and the owner's explicit project key choice
