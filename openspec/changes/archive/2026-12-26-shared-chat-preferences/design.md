## Context

The editor already persists preferences by user and agent.

## Goals / Non-Goals

Share preferences across clients while preserving chat history and connection selection.

## Decisions

Use the existing records, validate selections against available options and restore preferences for new chats. Only explicit choices write preferences.

## Risks / Trade-offs

Unavailable models fall back to defaults. A saved conversation retains its own settings until edited.
