## ADDED Requirements

### Requirement: Saved Git connection check
Settings SHALL let the owner explicitly check a saved GitHub or Gitea token and separately inspect read and write access for a selected repository without performing a push or revealing the token.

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
