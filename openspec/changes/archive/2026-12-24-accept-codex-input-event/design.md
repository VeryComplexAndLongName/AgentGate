## Context

The app server reports a userMessage item before the agent responds.

## Goals / Non-Goals

Allow normal input and output while refusing tools.

## Decisions

Extend the existing allowlist with userMessage. Test both outcomes with the same initial turn.

## Risks / Trade-offs

Unknown item types still fail closed.
