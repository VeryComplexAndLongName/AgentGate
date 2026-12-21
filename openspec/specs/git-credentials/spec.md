# git-credentials Specification

## Purpose

Avoid repeat token entry without sharing credentials between services or users.

## Requirements

### Requirement: Private credential settings
Only the owner SHALL save, replace or remove encrypted credentials separately for GitHub, GitLab.com and the configured Gitea origin. Ordinary reads SHALL never return the token. Only an explicit copy request with fresh owner password verification SHALL return it.

#### Scenario: Settings after restart
- **WHEN** the server restarts with its private key and database
- **THEN** the owner can see which accounts are configured and viewers cannot access them

#### Scenario: Copy
- **WHEN** the owner requests a copy without a valid current password
- **THEN** the service rejects the request without revealing the token

#### Scenario: Replacement and removal
- **WHEN** a credential is replaced or deleted
- **THEN** subsequent operations stop using the previous value

### Requirement: Destination matching
AgentGate SHALL automatically supply the matching credential for clone, pull and push unless the owner supplies a one-time override or disables automatic use for that provider.

#### Scenario: Provider separation
- **WHEN** a repository uses an unrecognized or changed origin
- **THEN** previously saved credentials are never forwarded to that origin

#### Scenario: Stored push credential
- **WHEN** a matching account exists
- **THEN** the owner can confirm a push without entering its token again

### Requirement: Editable Gitea origin
Only the owner SHALL be able to save a validated HTTP or HTTPS Gitea hostname and optional port or restore the deployment default. The selection SHALL persist and govern cloning and Git operations, including the private worker.

#### Scenario: Destination change
- **WHEN** the owner changes the hostname, scheme or port
- **THEN** the new origin takes effect without a restart and neither the previous token nor a relay pinned to a different origin is used

#### Scenario: Invalid or stale input
- **WHEN** an edit supplies a malformed host, a URL with credentials, a path, an invalid port or an obsolete previous origin
- **THEN** the effective server remains unchanged

### Requirement: Saved Git connection check
Settings SHALL let the owner explicitly check a saved GitHub, GitLab.com or Gitea token and separately inspect read and write access for a selected repository without performing a push or revealing the token.

#### Scenario: Explicit check
- **WHEN** the owner tests a saved credential with automatic use disabled
- **THEN** the service checks the bound provider without changing the saved setting

#### Scenario: Repository access
- **WHEN** the owner supplies a repository on that origin
- **THEN** the result distinguishes authentication, fetch and push discovery and explains that branch rules still apply

#### Scenario: Uncertain or unsafe request
- **WHEN** a provider cannot be reached or redirects the check
- **THEN** affected results remain inconclusive and credentials never follow a redirect

#### Scenario: Refused destination
- **WHEN** a viewer requests a check or the submitted origin or repository does not match the saved provider
- **THEN** the service refuses the operation before contacting a provider

### Requirement: Repository permissions
The owner SHALL be able to check repository access by operation group and configure automatic routine writes separately per provider.

#### Scenario: Routine action
- **WHEN** the agent changes a PR, publishes a comment or requests a CI rerun
- **THEN** the service requires confirmation unless the owner enabled automatic use for that group

#### Scenario: Uncertain permissions
- **WHEN** a provider cannot attest write access without performing a change
- **THEN** settings distinguish unverified access from confirmed access
