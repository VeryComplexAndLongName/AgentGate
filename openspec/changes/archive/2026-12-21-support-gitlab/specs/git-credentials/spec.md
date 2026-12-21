## MODIFIED Requirements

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
