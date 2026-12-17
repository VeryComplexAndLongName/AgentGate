# Design

## Context

The development workers have separate rootless Docker engines, each with a persistent /ci-cache mount.

## Goals / Non-Goals

Reuse distributions across jobs without sharing credentials, checkouts, installed node_modules or test results.

## Decisions

Keep checked archives in an AgentGate subdirectory. Verify pinned SHA-256 digests before each extraction to private scratch space. On a miss use a temporary file and atomic rename. Reuse npm's integrity-checked cache and Go's module and build caches within the trusted private runner pool. Force test execution on every build.

## Risks / Trade-offs

A cold runner or a changed version needs network access once. Do not mount writable caches from untrusted jobs. Keep the public GitHub mirror out of the private CI trust boundary.
