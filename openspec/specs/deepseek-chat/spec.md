# deepseek-chat Specification

## Purpose

Offer DeepSeek as an optional coding provider while preserving personal Codex sessions.

## Requirements

### Requirement: DeepSeek key

Only the owner SHALL manage the encrypted DeepSeek API key. Settings reads and agent processes SHALL NOT receive the persistent plaintext key.

#### Scenario: Key management

- **WHEN** the owner saves, replaces or deletes the key
- **THEN** subsequent DeepSeek tasks use the current setting and Git accounts are unaffected

### Requirement: Provider-bound conversations

The owner SHALL be able to start a DeepSeek coding conversation in a registered project and continue it from another device. Existing Codex conversations SHALL stay on Codex.

#### Scenario: Remote task

- **WHEN** the owner sends a message then disconnects
- **THEN** the server keeps processing the turn and stores replies and tool activity

#### Scenario: Tool permission

- **WHEN** DeepSeek requests permission for a tool
- **THEN** the owner can approve or deny the request from chat

#### Scenario: Missing key

- **WHEN** DeepSeek has no configured key
- **THEN** the chat directs the owner to Settings without launching a paid request
