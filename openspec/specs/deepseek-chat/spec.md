# deepseek-chat Specification

## Purpose

Offer DeepSeek as an optional coding provider while preserving personal Codex sessions.

## Requirements

### Requirement: DeepSeek key

The owner and each Developer SHALL manage only their own encrypted DeepSeek API key. Settings reads and agent processes SHALL NOT receive the persistent plaintext key.

#### Scenario: Key management

- **WHEN** a user saves, replaces or deletes the key
- **THEN** that user's subsequent DeepSeek tasks use the current setting and Git accounts are unaffected

### Requirement: Provider-bound conversations

The owner and Developers SHALL be able to start a DeepSeek coding conversation in a registered project and continue it from another device. Existing Codex conversations SHALL stay on Codex.

#### Scenario: Remote task

- **WHEN** a user sends a message then disconnects
- **THEN** the server keeps processing the turn and stores replies and tool activity

#### Scenario: Tool permission

- **WHEN** DeepSeek requests permission for a tool
- **THEN** the initiating account can approve or deny the request from chat

#### Scenario: Missing key

- **WHEN** DeepSeek has no configured key
- **THEN** the chat directs the user to Settings without launching a paid request

### Requirement: Visible response streaming
The DeepSeek adapter SHALL deliver visible answer fragments as available, reconcile committed ACP messages and omit private thinking.

#### Scenario: Delayed ACP message
- **WHEN** the provider streams text before a complete ACP block
- **THEN** the chat renders progress and retains a single copy after reload

#### Scenario: Tools and plans
- **WHEN** ACP reports a command, file edit or plan
- **THEN** the transcript identifies the activity and preserves the supplied result

### Requirement: Deferred DeepSeek execution
The service SHALL defer inference until admission and verify the configured credential before dispatch.

#### Scenario: Key removed while waiting
- **WHEN** a queued turn reaches dispatch with no usable key
- **THEN** the turn fails without sending a paid request
