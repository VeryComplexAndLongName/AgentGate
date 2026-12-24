## ADDED Requirements

### Requirement: Assisted stages and review
AgentGate SHALL run selected Workbench stages with the chosen provider and require explicit owner approval for changes to the checkout.

#### Scenario: Applying a preview
- **WHEN** the owner approves a preview for an unchanged checkout
- **THEN** only reviewed files are written

#### Scenario: Stale preview
- **WHEN** the branch, revision or affected contents have changed
- **THEN** the worker refuses the write

### Requirement: Local attribution
New clones SHALL receive an initial repository-local identity.

#### Scenario: Existing author
- **WHEN** a checkout already has local author details
- **THEN** the service preserves them
