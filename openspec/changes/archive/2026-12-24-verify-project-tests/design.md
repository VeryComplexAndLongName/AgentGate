## Context
The owner selects files for a disposable Workbench snapshot. Approval rechecks its digest.

## Decisions
Use one fixed offline Go test invocation for a single package. Copy ordinary Go files and module metadata into the digest and run in a separate namespace before opening the agent broker. Only explicitly selected source files go to the agent. Preserve bounded text output with the stage result. Fail closed on missing prerequisites, build errors, empty runs and timeouts.

## Risks
Large or dependent projects may exceed the snapshot or lack offline dependencies. Show the failure and leave the checkout untouched. Local tests execute project code, so restrict the feature to trusted repositories.
