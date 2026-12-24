## ADDED Requirements

### Requirement: Live Workspace summary
The Workspace header SHALL show the visible workspace count, available and total agents, and the active task count for users with task access. The wide header SHALL be 124 CSS pixels tall with the summary centered and the illustration on the right.

#### Scenario: Visible tab
- **WHEN** the Workspace tab remains visible
- **THEN** the catalog refreshes 30 seconds after each completed read and active tasks refresh after four seconds

#### Scenario: Registration changes
- **WHEN** the user adds, forgets or clones a workspace
- **THEN** the catalog refreshes immediately after success

#### Scenario: Narrow header
- **WHEN** the header cannot fit all columns
- **THEN** the counts and actions remain readable without horizontal scrolling.
