# Proposal

## Why

A cold Playwright image pull plus Go setup can exceed the five-minute short slot. A shared development runner has already completed the full suite.

## What Changes

Route verification to the existing longer-lived PR pool. Cancel obsolete checks on the same PR and keep main checks independent.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

Gitea CI only. No user behavior changes or new runner registration.
