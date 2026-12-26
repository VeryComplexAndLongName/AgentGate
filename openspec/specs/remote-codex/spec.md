# remote-codex Specification

## Purpose

Operate Codex on a server repository from a browser and keep the work alive when the client goes offline.

## Requirements

### Requirement: Subscription only
The service SHALL check the Codex account before starting work and use only a registered, revalidated workspace. Each Developer SHALL use their own ChatGPT sign-in for new Codex conversations. The owner may manage a project API key.

#### Scenario: Wrong billing mode
- **WHEN** a personal Codex worker reports API key authentication
- **THEN** no inference request is sent

#### Scenario: Personal sign-in
- **WHEN** a Developer connects ChatGPT in Agents
- **THEN** new Codex chats from the browser and VS Code use that Developer's profile

#### Scenario: Shared project
- **WHEN** a user continues an existing project API conversation
- **THEN** it retains its original billing mode

### Requirement: Durable conversations
The owner SHALL be able to start and resume conversations, select model and effort, see incremental text and tool activity, respond to approval requests and interrupt an active turn.

#### Scenario: Client goes offline
- **WHEN** the client disconnects during a turn
- **THEN** the server continues handling agent events and the owner can retrieve the result after signing in again

#### Scenario: Server restarts
- **WHEN** a turn was still active during a restart
- **THEN** the service records an interruption and keeps the previous conversation without replaying the prompt

#### Scenario: Permission requested
- **WHEN** the CLI asks for a command or file approval
- **THEN** the request remains pending until explicitly decided or withdrawn

### Requirement: Chat input readiness
The composer SHALL offer inline ChatGPT sign-in when required, preserve drafts during login, show selection controls only for available models and keep choices visible inside the viewport.

#### Scenario: Signed-out composer
- **WHEN** the owner enters text without an active ChatGPT connection
- **THEN** the composer offers sign-in without a blank model selector and retains the draft

#### Scenario: Keyboard actions
- **WHEN** a signed-in owner presses Enter with a message
- **THEN** it sends once while Shift+Enter inserts a newline

### Requirement: Markdown chat messages
The transcript SHALL render user and assistant messages as Markdown for Codex and DeepSeek, including headings, emphasis, lists, links, tables, inline code and fenced code. Copying a message SHALL preserve its source.

#### Scenario: Streaming and history
- **WHEN** a Markdown reply arrives in parts and the conversation is later reopened
- **THEN** the transcript formats the accumulated text and displays one final formatted reply

#### Scenario: Untrusted content
- **WHEN** a message contains raw HTML, images or links outside HTTP and HTTPS
- **THEN** the transcript does not execute markup, load images or activate those links

#### Scenario: Narrow viewport
- **WHEN** a table or code sample exceeds the message width
- **THEN** the content can scroll locally without widening the transcript

### Requirement: Responsive workbench
The workbench SHALL use the available window width with small outer gutters. Chat SHALL adapt to the space below the header as the browser resizes.

#### Scenario: Resize an open conversation
- **WHEN** the window changes between a wide desktop and a narrow viewport
- **THEN** the conversation expands or contracts without a reload, the composer remains reachable and the page does not scroll sideways

### Requirement: Code blocks in conversations
Chat SHALL highlight supported code blocks in both themes and offer an accessible copy button per block. Copy SHALL use the literal code independently of message copy.

#### Scenario: Mixed languages
- **WHEN** a message contains several fenced blocks including an unknown language
- **THEN** the supported language is highlighted, other text remains readable and each button copies only its own code

#### Scenario: Clipboard denied
- **WHEN** the browser refuses clipboard access
- **THEN** the user receives feedback and can retry

### Requirement: Shared agent transcript
The owner SHALL see a consistent transcript for Codex and DeepSeek including messages, tool progress, plans, file changes and approvals when supplied.

#### Scenario: Restored conversation
- **WHEN** the owner opens a saved chat
- **THEN** the client renders provider-independent activity details and Markdown in order without losing historical events

### Requirement: Queued coding turns
The composer SHALL indicate a queued turn and permit cancellation before dispatch.

#### Scenario: Worker is occupied
- **WHEN** another conversation is running
- **THEN** an eligible independent turn waits for admission and remains visible across sessions

### Requirement: Owner Codex connection in web chat
The service SHALL default new Codex conversations to ChatGPT and require an explicit owner selection for project billing. Existing conversations SHALL retain their original route.

#### Scenario: Saved project key
- **WHEN** the owner starts a new web chat with a saved key
- **THEN** ChatGPT is selected and the key remains saved

#### Scenario: Explicit project choice
- **WHEN** the owner selects the project connection before the first message
- **THEN** the server uses that route or reports an error without switching connections

#### Scenario: Personal accounts
- **WHEN** a Developer starts a new Codex chat
- **THEN** the project option is unavailable and the server rejects an attempt to select it

### Requirement: Default chat agent
The web composer and VS Code extension SHALL use the last explicitly selected available agent for new conversations, otherwise prefer DeepSeek when offered and preserve the original provider for existing chats.

#### Scenario: Switch agent
- **WHEN** a user starts a new conversation after choosing Codex in either interface
- **THEN** Codex is selected when available and the user may select DeepSeek before sending

#### Scenario: Continue a conversation
- **WHEN** a user reopens a chat
- **THEN** the original provider remains selected and switching requires a new chat

### Requirement: Shared chat preferences
The web composer SHALL share model and effort preferences with VS Code per user and agent. It SHALL preserve the saved conversation settings until explicitly changed.

#### Scenario: New chat
- **WHEN** a user opens a new web chat
- **THEN** the selected agent uses its last supported choices from either interface

#### Scenario: Change a choice
- **WHEN** a user chooses a model or effort in the web composer
- **THEN** the choice is saved for that agent and is available on reopening VS Code

#### Scenario: Missing options
- **WHEN** a stored option is unavailable
- **THEN** the composer uses a supported default without writing a preference
