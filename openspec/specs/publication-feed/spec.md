# publication-feed Specification

## Purpose
Expose checked AgentGate release metadata and dated editorial files to the public site.

## Requirements

### Requirement: The latest release matches the source

AgentGate SHALL publish release-history.json in the checked tree.

#### Scenario: A version changes

- **WHEN** a new version is prepared
- **THEN** the release command records its source revision, date and summary and CI checks the latest version against the server and API.

### Requirement: Editorial source files

The published tree SHALL provide dated articles and their channel-specific companions under docs/articles.

#### Scenario: An article is scheduled

- **WHEN** a dated article and its companions are reviewed
- **THEN** they are available to the homepage through the checked mirror.
