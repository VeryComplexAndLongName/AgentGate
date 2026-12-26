## Context

The editor already supports per-chat connection selection. The server persists project routes in project_chats.

## Goals / Non-Goals

Align web and editor defaults without modifying stored credentials or developer access.

## Decisions

Use one validated connection field on new chats. Default to the subscription, require explicit project selection and retain the stored route for subsequent messages.

## Risks / Trade-offs

Clients that previously relied on implicit project billing must explicitly select it. Show unavailable options and prevent automatic fallback.
