---
title: From a passing test to a reviewed pull request
published: false
description: Review a Git diff in AgentGate and match the pull request head to the revision tested by CI before merging.
tags: opensource, selfhosted, ai, git
cover_image: https://openspec-ui.dev/static/img/articles/agentgate-pr-review/cover.png
canonical_url: https://openspec-ui.dev/articles/agentgate-pr-review/
---

*First published on [openspec-ui.dev](https://openspec-ui.dev/articles/agentgate-pr-review/).*

A green CI badge can survive long enough to mislead you after a push. Try asking your coding agent for two commit IDs instead of asking whether the build passed.

## Give the agent a specific revision to inspect

In AgentGate, open **Git** for the project. Review the diff, select the files that belong together and commit them on the feature branch. Selection is by file. If a test file also contains an unrelated edit, split the edits before committing.

Use **Sync** to push the branch to the intended remote. Check the destination and commit in the confirmation. With a matching scoped repository account, ask the agent to open the PR against the intended base. Review the request before approving it.

## Ask for evidence

For a PR on origin, try this prompt.

> Read PR #42 and its required checks. Give me the full current head SHA and the SHA each check ran against. List missing checks and pending reviews. Do not write anything.

![Agent chat reports PR 42, its full head commit, two passing checks and a pending review](https://openspec-ui.dev/static/img/articles/agentgate-pr-review/cover.png)

The sample answer gives a head starting with `b8c235e` and reports two successful checks. Use the provider's check details to verify the full IDs. The answer also tells you that the review is pending.

## Change one test and ask again

Imagine a reviewer wants a case covering tabs. Commit that test and push the same branch. The PR number stays at 42. The head changes.

| PR head | Tested commit | Decision |
| --- | --- | --- |
| b8c235e | b8c235e | Check review status |
| d41f820 | b8c235e | Wait for the new run |
| d41f820 | d41f820 | Verify results and reviews again |

The table uses short IDs for readability. Compare full IDs for the actual decision. A new push may also invalidate an approval.

Refresh the PR immediately before authorizing a merge. Check the current head, required results, review state and mergeability. If another commit arrived, repeat the review for that commit. Your original question about the build now has a precise answer tied to the code you intend to merge.

*Screenshots use example data.* [AgentGate workflow guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#git-review-and-ci)
