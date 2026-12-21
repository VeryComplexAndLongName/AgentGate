# repository-clone Specification

## Purpose

Clone a trusted remote project through the authenticated UI.

## Requirements

### Requirement: Owner-controlled repository cloning
The service SHALL accept GitHub, GitLab.com and configured Gitea repositories from the owner only and clone into a new directory under the project root.

#### Scenario: Successful clone
- **WHEN** Git finishes cloning a valid repository
- **THEN** the new folder appears as a Codex workspace and the owner can start chat

#### Scenario: Refused input
- **WHEN** a viewer requests a clone or an owner supplies an untrusted source, unsafe name or occupied path
- **THEN** the service rejects the operation without altering existing content

#### Scenario: Private repository
- **WHEN** a temporary access token is supplied
- **THEN** it is absent from stored remotes, API results and process arguments

#### Scenario: LAN source
- **WHEN** Gitea is reachable through the optional laptop relay
- **THEN** only fixed credential checks, Git smart HTTP reads, restricted repository API reads and explicitly enabled authenticated pushes and repository API writes for the configured host pass through it

#### Scenario: Relay check
- **WHEN** the private relay receives an authenticated credential check
- **THEN** it returns only diagnostic states for its configured host and respects the relay push policy

#### Scenario: Nested namespace
- **WHEN** the owner clones a GitLab.com project in a subgroup
- **THEN** the complete validated namespace is retained and the project name supplies the default folder
