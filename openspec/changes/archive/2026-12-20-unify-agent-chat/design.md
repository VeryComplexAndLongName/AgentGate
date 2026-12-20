## Context

Codex uses App Server and DeepSeek uses dsh over ACP. The installed ACP server emits committed text blocks. As in OpenSpec UI's ACP and Claude adapters, provider details belong at the adapter boundary.

## Goals / Non-Goals

Preserve both protocols and existing threads. Share the transcript and managed Git tool. Keep Claude as a design reference pending credentials. Do not grant unrestricted network access or provide a general credential helper.

## Decisions

- Map provider notifications to common activities. Keep visible text separate from reasoning, command output and diffs. Observe text events at the DeepSeek broker and reconcile committed text without duplicates.
- Expose a temporary loopback MCP tool only during the selected turn. Resolve an existing named remote in the registered checkout. Check automatic use and origin, ask the owner before pull or push and recheck the selected revision. No arbitrary URLs, commands or secrets in the tool schema.
- Keep provider authorization inside the Git worker HTTP transport. Confine Git subprocesses to a short-lived endpoint for the requested service and repository. Preserve mutual TLS and relay policy.

## Risks / Trade-offs

- Provider events can differ between versions. Preserve ACP-only fallback and historical events. Avoid claiming progress where the provider supplies none.
- Commands run in a shared trust domain. Expire the tool on cancellation, require a decision for mutations, and return bounded status messages only.
