---
title: From VS Code to web chat with the same agent
published: false
description: Switch between Codex and DeepSeek and check which model and reasoning effort AgentGate restores for each one.
tags: opensource, selfhosted, ai, devops
cover_image: https://openspec-ui.dev/static/img/articles/agentgate-chat-preferences/cover.png
canonical_url: https://openspec-ui.dev/articles/agentgate-chat-preferences/
---

*First published on [openspec-ui.dev](https://openspec-ui.dev/articles/agentgate-chat-preferences/).*

When a new chat opens with the wrong agent, check whether you opened a saved conversation. In AgentGate those two actions have different results.

Here's a quick way to see the difference with the web chat and the bundled VS Code panel. Use the same login on the same server, with both agents available.

1. In a new browser chat, choose **DeepSeek V4 Pro** and **high**. Send a task if you want a saved conversation to reopen later.
2. Open a trusted workspace with **Open in VS Code with agents**. After confirming access, click **AgentGate** in the status bar. Select Codex in a new chat and choose an available model and effort.
3. Return to the browser. Choose **New chat**. The composer should show Codex and its saved settings.
4. Switch to DeepSeek. Check the model and effort beside the message field.

![DeepSeek V4 Pro and high effort restored in a new chat](https://openspec-ui.dev/static/img/articles/agentgate-chat-preferences/cover.png)

The result in step four explains why a single global model setting would be awkward. The last agent tells AgentGate where to start. Each agent has its own model and reasoning effort, so a change to Codex leaves your DeepSeek choices available.

Now reopen the earlier DeepSeek conversation. It stays with DeepSeek even if your next new chat starts with Codex. To switch agents, use **New chat**.

One more detail for owners. If you used the paid project key in a previous Codex conversation, the next new Codex chat still starts with **ChatGPT subscription**. AgentGate remembers your agent choice and asks you to choose project billing explicitly.

*Screenshot uses example data.* [AgentGate workflow guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#chat-approvals-and-recovery)
