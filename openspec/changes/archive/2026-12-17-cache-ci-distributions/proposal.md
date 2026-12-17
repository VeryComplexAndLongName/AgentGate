# Proposal

## Why

Ephemeral CI containers were downloading Go and Node.js on every run. The shared PR runners already have persistent package volumes.

## What Changes

Cache verified Linux distribution archives, npm content and Go modules and compilation outputs. Reuse the Playwright image in each existing Docker engine.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

Gitea CI only. No application changes or new infrastructure.
