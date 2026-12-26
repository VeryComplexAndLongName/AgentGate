---
title: One server, two developers, separate projects
published: false
description: Set up a Developer account with access to shared DeepSeek and compare its task history with the owner's view.
tags: opensource, selfhosted, ai, devops
cover_image: https://openspec-ui.dev/static/img/articles/agentgate-separate-projects/cover.png
canonical_url: https://openspec-ui.dev/articles/agentgate-separate-projects/
---

*First published on [openspec-ui.dev](https://openspec-ui.dev/articles/agentgate-separate-projects/).*

Before giving a colleague access to your AgentGate VM, ask them to open **Tasks** in a second browser. It takes one small request to verify what each person can see.

## Set up the experiment

Use a server with the isolated Linux coding runtime configured. Prepare two separate trusted checkouts, shop and catalog. In this example Alex owns the server and Mira will use catalog.

1. Alex opens **Users** and creates Mira's account with the **Developer** role. Choosing the default Viewer role would give Mira a view of the owner's catalog.
2. Mira signs in separately and registers catalog under **Workspaces / Add workspace**.
3. Alex saves the shared DeepSeek key in **Settings / Credentials**. Mira selects **Use in chat** for catalog and selects DeepSeek.

Mira can use DeepSeek without seeing the key. For Codex she signs in with her own ChatGPT account under **Agents**. Managed Git credentials and repository cloning belong to the owner.

## Run one task from each login

Alex starts the shop tests. While they run, Mira asks DeepSeek to find the catalog tests that cover unavailable products and report their filenames.

![Alex sees Mira's queued catalog task and the running shop task](https://openspec-ui.dev/static/img/articles/agentgate-separate-projects/cover.png)

The owner sees two rows. Alex can tell that #22 belongs to Mira and that it is waiting for the current operation to end.

![Mira sees only her own queued DeepSeek task for catalog](https://openspec-ui.dev/static/img/articles/agentgate-separate-projects/developer.png)

The same task appears in Mira's browser. She can open her own chat and cancel #22. She cannot see Alex's test run or stop it. A single worker still serves the two accounts.

## Try a handoff

If the agent needs approval, Mira can switch from her laptop to her phone and reopen the conversation as Mira. The person who started the chat must approve requests and send follow-up messages.

The owner has a different kind of access. Alex can read Mira's conversation and stop the turn, including from the owner's task list. Alex cannot approve a request on Mira's behalf.

That last distinction is worth explaining before the first prompt. The isolated worker limits what the process can reach on disk. The server owner can still read the conversation.

*Screenshots use example data.* [AgentGate workflow guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#owner-and-viewer-access)
