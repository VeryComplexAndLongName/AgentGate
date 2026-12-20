# Design

## Context

Chat uses react-markdown. Git operations share one trusted Gitea origin and optionally use a laptop relay pinned to a single destination.

## Goals / Non-Goals

Support local highlighting in both themes and origin changes without a service restart. Keep the GitHub origin fixed and preserve existing repository remotes.

## Decisions

Use local highlight.js grammars through lowlight and render tokens as React text and spans. Preserve source text for clipboard writes and fall back to plain text for unsupported or large blocks.

Persist an owner override in SQLite. Capture the effective origin for each operation and propagate it through the private worker socket. Keep the relay pinned to its original target. Other destinations use direct connections with an explicit notice. Reset restores the configured default. A stored token for a different origin stays unavailable until the original origin is restored or the token is replaced.

## Risks / Trade-offs

Validate host and port on the server and reject stale edits. A different LAN host must be reachable directly or the operator must retarget the relay configuration separately.
