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

### Requirement: The first walkthrough has a DEV edition

The publication tree SHALL include a dated DEV companion for the laptop-to-phone article.

#### Scenario: The editor imports the article

- **WHEN** the homepage reads the DEV edition
- **THEN** the companion names the original canonical URL and uses publicly accessible illustrations.

### Requirement: Weekly AgentGate tutorials
The editorial source SHALL include five illustrated AgentGate tutorials and their standalone DEV editions, dated weekly from 2026-12-30 through 2027-01-27.

#### Scenario: Import the series
- **WHEN** the homepage imports the series
- **THEN** each DEV edition links to its matching canonical article and uses public images from that article
- **AND** the series adds no LinkedIn entries
