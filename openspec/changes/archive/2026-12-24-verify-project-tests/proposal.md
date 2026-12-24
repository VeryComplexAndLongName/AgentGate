## Why
A model can review code without running its tests. Owners need evidence from the exact code they approve.

## What Changes
Verify runs the selected Go package tests before agent review, records the outcome and blocks task completion on failure. Other selections retain inspection with an explicit status.

## Capabilities
### Modified Capabilities
- workbench-layout: Show automatic test results with the stage report.

## Impact
Linux stage runner, saved results, API, UI and documentation.
