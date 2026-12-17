# Proposal

## Why

The shared workers run a Python admission client before Bash steps. The upstream Playwright image lacks that runtime.

## What Changes

Prepare a local browser image with Python on each development worker and use it in CI.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

Only the CI image and worker cache change. No new runner or product dependencies.
