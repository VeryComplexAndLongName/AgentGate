## Context

The server binds a provider to each conversation.

## Goals / Non-Goals

Prefer DeepSeek in the two chat interfaces. Preserve existing conversations and API defaults.

## Decisions

Choose DeepSeek when listed by the interface. Reset the choice on New chat and provide guidance for locked selectors.

## Risks / Trade-offs

DeepSeek requires a configured worker and key. Keep setup feedback visible.
