# Design

## Context

A personal Linux installation may share a VM with unrelated services.

## Goals / Non-Goals

Private SSH access and persistent service management. No public TLS endpoint or multi-tenant code execution.

## Decisions

Use a loopback listener and existing SSH transport. Use socket activation and separate service accounts. Keep deployment paths and credential material out of Git. Grant the web process read-only project access. Limit worker resources with systemd. Back up state offline.

## Risks / Trade-offs

Systemd units require installation by an administrator. A server restart interrupts work. Disk and memory usage depend on project tooling. Roll back binaries and storage together.
