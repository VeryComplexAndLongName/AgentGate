## ADDED Requirements

### Requirement: Accurate merge receipts
The service SHALL distinguish verified merges from accepted requests where the final result is unknown.

#### Scenario: Empty merge response
- **WHEN** Gitea accepts a merge without returning a receipt
- **THEN** the service reads the PR and reports the verified number and merge commit if available

#### Scenario: Verification failure
- **WHEN** the provider accepts the merge but the result cannot be confirmed
- **THEN** the tool requests inspection of the PR without repeating the merge or inventing a result
