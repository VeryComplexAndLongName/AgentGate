## Context

The catalog and running task list already refresh independently.

## Decisions

Reuse the current session responses. Poll the catalog every 30 seconds and keep the four-second task interval. Use container queries to fit narrow layouts. Count agents by reported availability.
