# Design

## Context

The web process is the only service with access to the private database. The Git worker already accepts per-operation credentials and validates destination URLs.

## Goals / Non-Goals

One account per configured provider. Preserve explicit one-time overrides and the push confirmation. Allow an explicit clipboard copy after owner password verification, with rate limiting. No import of CLI credentials or automatic push.

## Decisions

Encrypt credentials using AES-256-GCM with fresh nonces, authenticating the exact provider and origin. Keep the key outside SQLite. Use a private systemd credential on the host. Store only nonsecret metadata in the browser response. Match only normalized allowlisted URLs, and revalidate the selected remote in the worker. Use secrets only in Git transfers and explicit owner-authorized copy responses. A per-provider switch pauses automatic use.

## Risks / Trade-offs

A compromised application host can access credentials. Restore the matching key with the database or replace saved tokens. The final LAN hop to HTTP Gitea carries credentials without encryption. Inform the owner before saving.
