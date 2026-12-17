# Design

## Context

The server persists chat events independently of the browser and already gates one active operation at a time. Registered Codex folders are available for both agents.

## Goals / Non-Goals

Support asynchronous DeepSeek coding turns and follow-ups, separate secrets and explicit approvals. Do not copy existing Codex prompts to a new provider.

## Decisions

Launch dsh through a dedicated socket. Broker model traffic on the web side with a short-lived credential restricted to a fixed DeepSeek API route. Keep persistent secrets out of the worker. Use owner-only settings, authenticated encryption and the existing private key with distinct associated data. Use the existing chat lifecycle with an explicit provider binding.

## Risks / Trade-offs

A coding worker can read project files. Use only trusted workspaces and review requested permissions. An active session can use paid inference. Use local doubles for automated verification.
