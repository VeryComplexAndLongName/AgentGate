## ADDED Requirements

### Requirement: Code blocks in conversations
Chat SHALL highlight supported code blocks in both themes and offer an accessible copy button per block. Copy SHALL use the literal code independently of message copy.

#### Scenario: Mixed languages
- **WHEN** a message contains several fenced blocks including an unknown language
- **THEN** the supported language is highlighted, other text remains readable and each button copies only its own code

#### Scenario: Clipboard denied
- **WHEN** the browser refuses clipboard access
- **THEN** the user receives feedback and can retry
