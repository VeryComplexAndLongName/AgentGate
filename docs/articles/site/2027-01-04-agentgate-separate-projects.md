---
product: agentgate
title: One server, two developers, separate projects
summary: Set up a Developer account with access to shared DeepSeek and compare its task history with the owner's view.
cover: cover.png
cover_alt: Alex sees Mira's queued catalog task and the running shop task
---

Alex maintains the shop service. Mira is writing tests for the catalog. They want to use the same [AgentGate](/agentgate/) server with separate checkouts and one shared DeepSeek connection.

Before creating an account, agree on who can read the work. **The owner can read every conversation.** A Developer has a separate project list and history, but the owner can still inspect the prompts and replies.

## Prepare a separate workspace

Alex checks that the isolated Linux coding runtime is installed and working. Developer access requires it. The worker receives the selected project, with sibling projects and host credentials outside its mount.

In **Users**, Alex creates an account for Mira and selects **Developer**. The default **Viewer** role gives access to the owner's workspace catalog and agent availability. Mira needs a role that lets her register a project and start a coding turn.

Mira signs in with her own account. In **Workspaces / Add workspace** she enters the folder name for her prepared checkout, catalog. Alex has already configured DeepSeek under **Settings / Credentials**. Mira can use that connection without seeing the key. If she wants to use Codex, she signs in with her own ChatGPT account under **Agents**.

## Compare the same task from both accounts

Mira selects **Use in chat** for catalog, selects DeepSeek and asks it to list the tests for out-of-stock products without changing files. Alex is already running tests in shop.

![Alex sees Mira's queued catalog task and the running shop task](cover.png)

Alex sees both tasks. The owner can open either conversation and stop either coding turn. In particular, **Stop all** here would reach both projects.

![Mira sees only her own queued DeepSeek task for catalog](developer.png)

Mira sees #22 and her own catalog workspace. She can cancel her queued turn. The message about a current operation explains the wait, while the other account's task details stay out of her list.

## Who answers an approval request?

Suppose Mira's agent asks to run a command. Alex can inspect the request and stop the turn. Only Mira can approve it or continue that conversation. She can sign in on another device with the same account to respond.

The two projects share a queue. When both people have work waiting, AgentGate rotates between accounts. Separate checkouts keep their edits apart while the scheduler decides whose turn runs next.

*Screenshots use example data.* [AgentGate workflow guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#owner-and-viewer-access)
