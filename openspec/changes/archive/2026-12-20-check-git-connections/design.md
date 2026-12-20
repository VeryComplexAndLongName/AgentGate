## Context

The web process decrypts credentials. Git can run under a separate identity with exclusive access to relay client keys. Provider token scopes and repository membership differ.

## Goals / Non-Goals

Show authentication and effective Git access on demand. Do not retain results, change automatic use, test branch rules or perform a push.

## Decisions

- Bind the request to the current origin and use the saved secret even when automatic use is off. Accept only owner/name or the corresponding clean URL.
- Check authenticated user identity and GET Git upload and receive advertisements. Token scopes alone cannot establish access. Treat network failures, redirects and ambiguous responses as unknown.
- Use the existing worker socket and a dedicated mutually authenticated relay operation returning only status values. Keep relay push policy effective. Limit request durations and never forward provider error bodies.

## Risks / Trade-offs

- A public read does not prove token validity. Keep results separate. Push discovery cannot guarantee branch or hook acceptance.
- A restricted identity API may prevent verification. Show an inconclusive result. Old relays require upgrading.
