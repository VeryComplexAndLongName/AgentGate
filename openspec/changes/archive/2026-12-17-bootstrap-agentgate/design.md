# Design

## Context

The first target is a small Linux VM. Contributors also work on Windows. The public mirror must contain no workstation paths or secrets.

## Goals / Non-Goals

Ship a usable local catalog and a repeatable build. Remote access, authentication, sessions and tool execution are later changes.

## Decisions

- Build the React client first and embed it in Go. Bind to IPv4 loopback, restrict Host and check browser origins. Avoid a second production service.
- Store canonical absolute directory paths and a provider identifier in SQLite. A unique constraint protects against parallel duplicates. Never delete project files.
- Resolve a fixed list of command names on PATH without executing them. Keep availability distinct from account authorization.
- Keep CI and authoritative commits in Gitea. Publish checked results to a protected GitHub main.

## Risks / Trade-offs

Loopback still trusts local processes. Use only a trusted single-user workstation. A registered directory might later disappear or change ownership. Future execution must revalidate it and check permissions.
