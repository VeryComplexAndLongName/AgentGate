---
product: agentgate
title: From a passing test to a reviewed pull request
summary: Review a Git diff in AgentGate and match the pull request head to the revision tested by CI before merging.
cover: cover.png
cover_alt: Agent chat reports PR 42, its full head commit, two passing checks and a pending review
---

The postcode tests passed locally. A reviewer then asked for a case with a tab before the postcode. You added the test and pushed again. The pull request still has a green check. Which commit did it test?

Use [AgentGate](/agentgate/) to follow the change from the local diff to the provider's CI results. This example assumes the owner has a scoped account for the repository and a matching remote named origin.

## Review what will leave the VM

Open **Git** beside the workspace or in the chat header. In **Changes**, inspect the diff for each modified file. In shop, the implementation trims surrounding whitespace and the test checks that the internal space survives. Leave unrelated edits out of the selection. AgentGate commits whole files, so separate unrelated hunks in the checkout first.

Check the branch, author and message. Commit the selected files, then note the new short revision in the Git header.

In **Sync**, select origin and verify the branch and revision before confirming the push. For agent-managed transfers, review **Use automatically** for the matching credential and inspect the proposed transfer before approving it.

## Open the pull request

Ask the agent to create a PR from `fix/postcodes` into `main` on origin. Include the intended behavior and the tests you ran. Check the source, target and title before authorizing the action.

For an existing PR, ask a read-only question.

> Inspect PR #42 on origin. Return its full head SHA, the revision and result of each required CI check, and the review status. Flag missing or pending checks. Make no changes.

![Agent chat reports PR 42, its full head commit, two passing checks and a pending review](cover.png)

In this example, both runs match the head beginning with `b8c235e20194`. Review is still pending. The short ID in Git helps locate the commit. Compare full IDs in the provider's PR and CI details.

## Repeat the check after a push

Suppose the new tab test changes the head to `d41f820` and the last passing run still points to `b8c235e`. Wait for results for the new head. Check the updated diff and whether the provider still counts the earlier approval.

Immediately before merging, refresh the PR. Confirm the intended head, required checks, reviews and mergeability. If the head moves, repeat the comparison. Authorize the merge separately for the reviewed revision.

*Screenshots use example data.* [AgentGate workflow guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#git-review-and-ci)
