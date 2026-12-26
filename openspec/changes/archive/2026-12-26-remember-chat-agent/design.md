## Context

Model preferences already use a shared store.

## Goals / Non-Goals

Restore the agent without changing billing or saved conversations.

## Decisions

Persist explicit selection separately from model choices. Read it on new chat and fall back when unavailable.

## Risks / Trade-offs

The latest explicit choice wins across clients.
