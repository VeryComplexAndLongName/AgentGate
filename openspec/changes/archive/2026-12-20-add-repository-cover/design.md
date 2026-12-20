# Design

## Context

The app mark uses two arches and a cyan dot. The repository opens with a text heading.

## Goals / Non-Goals

Connect the README to the app identity while preserving the heading and setup instructions. Leave the app and its icon unchanged.

## Decisions

Use a relative Markdown image with descriptive alt text so the same file works in both repositories and offline. Encode the artwork as a JPEG to reduce download size.

## Risks / Trade-offs

Compression can blur lettering. Inspect the encoded cover at a narrow width as well as full size.
