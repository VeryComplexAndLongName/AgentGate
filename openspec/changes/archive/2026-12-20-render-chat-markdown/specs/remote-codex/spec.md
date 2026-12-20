## ADDED Requirements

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
