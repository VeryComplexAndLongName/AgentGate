## Why

Remember the editor trust choice for each project and allow coding extensions to reach supported provider APIs without giving the workspace access to the host network.

## What Changes

- Add a default-on per-user trust checkbox for each registered workspace.
- Provide private HTTPS tunnels to supported providers in the isolated editor.

## Capabilities

### Modified Capabilities

- project-editor: Scope trust and provider access to the authorized workspace session.

## Impact

Editor workers, workspace API, SQLite preferences, browser UI and deployment documentation.
