# Design

## Context

The same short label can select runners with very different timeouts.

## Goals / Non-Goals

Keep Go, Node and browser verification together on the existing development pool. Leave server configuration and release capacity alone.

## Decisions

Use the shared hppmcp-pr label and limit the job to 25 minutes. Respect the pool's default resource limits. Use a concurrency key per pull request.

## Risks / Trade-offs

The first download on a fresh worker can take several minutes. Avoid unnecessary restarts and retain the complete gate.
