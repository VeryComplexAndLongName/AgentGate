# git-credentials Specification

## Purpose

Avoid repeat token entry without sharing credentials between services or users.

## Requirements

### Requirement: Private credential settings
Only the owner SHALL save, replace or remove encrypted credentials separately for GitHub and the configured Gitea origin. Ordinary reads SHALL never return the token. Only an explicit copy request with fresh owner password verification SHALL return it.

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
