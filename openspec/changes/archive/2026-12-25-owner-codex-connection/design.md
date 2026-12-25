## Context

The server already records the project route in project_chats. Queued and resumed turns use this record.

## Goals / Non-Goals

Choose the initial route in the editor without changing web chat defaults or exposing keys.

## Decisions

Return owner capabilities over the authenticated bridge. Resolve the connection on the first send and use the persisted route for later turns. Omitted editor choices use the subscription. Reject unauthorized choices and unavailable project connections.

## Risks / Trade-offs

Availability may change after opening the panel. Validate at submission and dispatch. Never switch billing routes on error.
