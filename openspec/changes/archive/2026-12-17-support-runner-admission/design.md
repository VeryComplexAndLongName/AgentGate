# Design

## Context

The admission hook uses Python's JSON and socket modules. The minimal Python package lacks JSON.

## Goals / Non-Goals

Preserve the runner's resource controls, share the cached Playwright layers and keep the application binary independent of Python.

## Decisions

Install the Python standard library once and explicitly exercise the imports during image build. Load the resulting tag into existing PR engines. Run the workflow through the runner's Bash entry point.

## Risks / Trade-offs

Workers need the local image before executing this workflow. Document how to restore the tag after a cache purge.
