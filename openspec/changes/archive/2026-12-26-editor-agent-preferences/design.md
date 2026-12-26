## Context

The server authenticates every editor request.

## Goals / Non-Goals

Restore choices across sessions without changing the default agent or billing route.

## Decisions

Store explicit selections by account and agent. Validate against the panel's available models and restore only supported options.

## Risks / Trade-offs

Changed model lists require a fallback. The last saved choice wins across panels.
