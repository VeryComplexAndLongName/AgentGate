# Design

## Context

The transcript merges streaming deltas and replaces them with the final reply. Splitting on triple backticks only recognizes a subset of code blocks.

## Goals / Non-Goals

Render both sides of the conversation in both themes. Keep commands, diffs, errors and approval details literal. Preserve the existing copy action and API.

## Decisions

Use react-markdown and remark-gfm to construct React nodes from each complete message string. Memoize by body so unchanged history is cheap during polling. Keep HTML inert, replace images with their descriptions and allow only explicit HTTP and HTTPS links in new tabs. Constrain wide tables and code to their own scroll areas.

Share a fluid outer gutter across workbench pages. Let a viewport-height grid measure the header and allocate the rest to chat. Keep compact dialogs and collapse the conversation list above the transcript on small screens.

## Risks / Trade-offs

An unfinished block can change shape as the next delta arrives. Reparse the current message to reconcile it with the final text. Test narrow screens and untrusted input.
