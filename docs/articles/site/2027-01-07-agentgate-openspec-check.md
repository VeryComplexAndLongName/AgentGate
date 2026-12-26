---
product: agentgate
title: Check an OpenSpec change before the agent writes code
summary: Verify the checkout, repair a missing scenario and run OpenSpec validation and Workbench diagnostics before handing off a change.
cover: cover.png
cover_alt: OpenSpec reports a missing scenario for Trim postcodes on the fix/postcodes branch
---

A customer pastes "  SW1A 1AA  " into a checkout form. The validator rejects it. The change proposal says to trim the postcode, but should the space in the middle survive?

Before handing this task to an agent, use [AgentGate](/agentgate/) to check the specification and make the expected result explicit. This example uses a Git checkout with OpenSpec initialized and the optional isolated Workbench runtime installed.

## Check the revision

Open **Workspaces** and find shop. Next to the workspace, open **Git**. Compare the branch and short commit ID with the revision you intend to review. Here the branch is `fix/postcodes` and the commit starts with `b8c235e20194`. Check the changed files too. A matching commit can have local edits on top of it.

![Git shows branch fix/postcodes and short commit b8c235e20194](git.png)

Close Git and open **OpenSpec** beside the same workspace. Confirm the directory, branch and the entry `trim-postcodes` under **Active changes**.

## Validate the change

Select **Validate specifications** and confirm the project check. AgentGate runs `openspec validate --all --strict` in the isolated checkout. The report below comes from a test project containing one change.

![OpenSpec reports a missing scenario for Trim postcodes on the fix/postcodes branch](cover.png)

The requirement in `openspec/changes/trim-postcodes/specs/checkout/spec.md` says the checkout shall trim surrounding spaces. The report identifies the missing scenario. Add this example beneath the requirement in the same file.

```markdown
#### Scenario: Padded postcode
- **WHEN** a customer enters "  SW1A 1AA  "
- **THEN** the validator receives "SW1A 1AA"
```

Now the expected value preserves the internal space. Save the file, refresh the project and run **Validate specifications** again.

![OpenSpec reports one passing change and zero failures](valid.png)

## Check the tools and hand off the work

Select **Diagnostics** under **Project checks**. This runs the separate Workbench workspace diagnosis. Read its findings for problems that could prevent a run. Both checks read the project without editing it. If the branch or head changed, refresh and verify the revision before continuing.

Review the proposal, design, delta and tasks together. Once approved, use **Open in chat** and name the change explicitly.

> Read trim-postcodes and its approved tasks. Add a test for the padded input, implement the smallest fix and run the checkout tests. Report the diff and results before committing.

Keep other writers out of the checkout during implementation. When the agent returns, check the test assertion for the space between the two parts of the postcode.

*Screenshots use example data.* [AgentGate workflow guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#develop-from-an-openspec-change)
