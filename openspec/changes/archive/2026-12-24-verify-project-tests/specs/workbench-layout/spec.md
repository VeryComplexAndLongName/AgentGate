## ADDED Requirements

### Requirement: Automatic Verify tests
AgentGate SHALL run the selected Go package tests in isolation before agent review and retain the result with the stage.

#### Scenario: Successful package
- **WHEN** Verify selects Go files from one package with passing tests
- **THEN** the owner sees the package, duration and test output and can review changes only while the tested inputs are unchanged

#### Scenario: Unsuccessful package
- **WHEN** the tests cannot run, fail or time out
- **THEN** Verify reports the failure and offers no task approval

#### Scenario: Inspection only
- **WHEN** the selection contains no Go files
- **THEN** the report explicitly states that no tests ran
