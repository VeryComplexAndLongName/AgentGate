## Context

The web chat already validates choices in the agent workers.

## Goals / Non-Goals

Match supported web choices without exposing credentials or changing billing.

## Decisions

Return DeepSeek choices on panel startup and load Codex models from the current user's subscription when selected. Keep the project route on its default model. Send model and effort with each turn and retain the existing fallback for older clients.

## Risks / Trade-offs

Account availability may change between selection and dispatch. Surface failures and allow a fresh lookup.
