---
title: Check an OpenSpec change before the agent writes code
published: false
description: Verify the checkout, repair a missing scenario and run OpenSpec validation and Workbench diagnostics before handing off a change.
tags: opensource, selfhosted, ai, devops
cover_image: https://openspec-ui.dev/static/img/articles/agentgate-openspec-check/cover.png
canonical_url: https://openspec-ui.dev/articles/agentgate-openspec-check/
---

*First published on [openspec-ui.dev](https://openspec-ui.dev/articles/agentgate-openspec-check/).*

A specification that says "trim the postcode" leaves room for two implementations. One removes spaces from the ends. Another removes every space, including the one between the two parts of a UK postcode.

Here is a small OpenSpec exercise to settle that question before asking a coding agent to edit a file.

## Start with the checkout

Use a test repository with OpenSpec initialized and the isolated Workbench tools installed on AgentGate. In **Workspaces**, open **Git** for your project. Check the branch, short commit ID and local changes against what you plan to review.

![Git shows the branch and short revision](https://openspec-ui.dev/static/img/articles/agentgate-openspec-check/git.png)

Open **OpenSpec** for that workspace. In the example, the repository is shop, the branch is `fix/postcodes` and the active change is `trim-postcodes`.

## Trigger a useful failure

In the change's `specs/checkout/spec.md`, put a single requirement under `ADDED Requirements`.

> The checkout SHALL trim surrounding spaces before postcode validation.

Give it the heading `### Requirement: Trim postcodes`. Leave out the scenario for the first run. Select **Validate specifications** and confirm the isolated check.

![OpenSpec reports a missing scenario for Trim postcodes on the fix/postcodes branch](https://openspec-ui.dev/static/img/articles/agentgate-openspec-check/cover.png)

The strict validator reports that the added requirement needs at least one scenario. This is a chance to give the agent an exact input and output.

```markdown
#### Scenario: Padded postcode
- **WHEN** a customer enters "  SW1A 1AA  "
- **THEN** the validator receives "SW1A 1AA"
```

Save the scenario under the requirement. Refresh and validate again.

![OpenSpec reports one passing change and zero failures](https://openspec-ui.dev/static/img/articles/agentgate-openspec-check/valid.png)

The new report shows one passing change. The example now gives a reviewer something concrete to test. A function that strips all spaces would produce `SW1A1AA` and fail the example.

## Run the second check

Click **Diagnostics** under **Project checks**. Validation checks the OpenSpec files. Diagnostics checks workspace readiness through OpenSpec Workbench. Inspect any blockers and resolve them before proceeding.

Review the change and tasks with the person responsible for approval. Then open the chat and ask the agent to read `trim-postcodes`, write a regression test for the exact example, implement the approved tasks and report test results. Keep the checkout free of competing edits while it works.

*Screenshots use example data.* [AgentGate workflow guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#develop-from-an-openspec-change)
