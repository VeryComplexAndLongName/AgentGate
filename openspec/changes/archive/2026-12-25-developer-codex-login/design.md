## Context

The owner already uses device authorization. Private workspaces use isolated workers.

## Decisions

Scope Codex profiles and device challenges by account. Use the same subscription connection for the developer's web and editor requests. Keep existing project conversations bound to their original billing mode. Use only approved provider hosts for isolated turns.

## Risks / Trade-offs

The developer must authorize their own account. The server must protect private Codex profiles.
