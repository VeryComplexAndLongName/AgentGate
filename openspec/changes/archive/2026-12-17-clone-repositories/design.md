# Design

## Context

The web process has read-only access to the project root. Only the worker should write. GitHub is reachable directly. Gitea may require the laptop's network.

## Goals / Non-Goals

Clone one repository into a fresh folder and register it with Codex. No arbitrary Git operations, SSH repository URLs, persistent credentials, submodules or automatic code execution.

## Decisions

Constrain sources to GitHub and an administrator-defined Gitea origin. Validate path segments before spawning Git with an isolated environment. Use a private socket worker in the Linux deployment. Return an asynchronous status so a dropped browser can reconnect. Store only a clean origin. For private LAN deployments forward a loopback Git read relay through SSH, limit it to smart HTTP fetch operations and validate its TLS certificate.

## Risks / Trade-offs

Clones use server disk and bandwidth. Permit one clone at a time, bound time and clean partial data. LAN clones need the laptop until transfer completes. The owner must trust a repository before running tasks.
