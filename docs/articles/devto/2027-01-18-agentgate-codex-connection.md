---
title: Which account pays for a Codex chat?
published: false
description: Trace a new Codex conversation to a personal ChatGPT subscription or an explicitly selected OpenAI project key.
tags: opensource, selfhosted, ai, devops
cover_image: https://openspec-ui.dev/static/img/articles/agentgate-codex-connection/cover.png
canonical_url: https://openspec-ui.dev/articles/agentgate-codex-connection/
---

*First published on [openspec-ui.dev](https://openspec-ui.dev/articles/agentgate-codex-connection/).*

You have a ChatGPT login and an OpenAI project key configured in AgentGate. You open a new Codex chat in VS Code. The last conversation used the project. Does the new one use it too?

Check the connection before you send. **ChatGPT subscription** is the default for every new Codex chat. AgentGate remembers that you chose Codex, while the connection starts fresh.

![A new Codex draft with the subscription selected](https://openspec-ui.dev/static/img/articles/agentgate-codex-connection/cover.png)

## Follow one draft through the two choices

Suppose the draft asks Codex to find tests for expired sessions. In the web composer, switch to **Project key (paid API)** and look at the same draft. The project connection uses its default model. Switch back to **ChatGPT subscription** to choose from the models and reasoning levels your account offers.

Until you send the first message you can still choose the connection. Once the chat starts, follow-ups use that connection. Reopen the chat in the browser and look for **Codex / Project key** or **Codex / ChatGPT**.

When you want a separate billing route for the next task, start a new chat. This works in the browser and in the AgentGate panel in VS Code.

## When the selector is missing

The project option belongs to the owner. A Developer connects a personal ChatGPT account in **Agents** and uses that account for Codex. If you're setting up a colleague, have them complete that sign-in themselves.

DeepSeek follows a different rule. The owner saves the shared API key in **Settings / Credentials**. Developers can use that connection without handling the key. Its API charges belong to the shared account.

*Screenshot uses example data.* [AgentGate workflow guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#chat-approvals-and-recovery)
