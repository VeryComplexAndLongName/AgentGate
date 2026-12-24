## Context

A nil Go slice becomes JSON null. Historical reports may contain that value.

## Goals / Non-Goals

Render the text and keep the next stage accessible.

## Decisions

Normalize new and saved reports. Guard the UI against missing edits.

## Risks / Trade-offs

The empty state must not offer approval.
