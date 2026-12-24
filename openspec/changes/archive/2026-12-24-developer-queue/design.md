## Context

The existing worker identities, Git credentials and ChatGPT login belong to the owner. The single worker slot is constrained by VM resources.

## Goals / Non-Goals

Allow Developers to run independent DeepSeek turns using personal keys. Preserve existing owner and viewer behavior. Do not share the owner's provider login, Git tools or checkout.

## Decisions

Persist account ownership explicitly. Use an isolated Linux worker with a private workspace, separate session state, and a one-turn inference broker. Permit only the intended user's operations and keep owner task oversight. Rotate among users with pending turns, preserving FIFO within each account.

## Risks / Trade-offs

The Linux host requires Bubblewrap and the supported DeepSeek runtime. Fail closed if unavailable. The queue stays serial and a restart interrupts outstanding work. Revoke sessions when changing roles and prevent removal of accounts with retained history.
