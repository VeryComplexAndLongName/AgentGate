---
product: agentgate
title: Which account pays for a Codex chat?
summary: Trace a new Codex conversation to a personal ChatGPT subscription or an explicitly selected OpenAI project key.
cover: cover.png
cover_alt: A new Codex chat shows ChatGPT subscription above a draft about expired sessions
---

Alex manages a private [AgentGate](/agentgate/) server. He has connected ChatGPT and saved an OpenAI project key for occasional project work. Mira has a Developer account on the same server. They both choose Codex. Which connection does each request use?

## Check the first message

Alex opens **New chat** and selects Codex. The connection beside the agent reads **ChatGPT subscription**. He can choose a model and effort from the options available to his account.

![A new Codex chat shows ChatGPT subscription above a draft about expired sessions](cover.png)

Alex sends a request to find tests for expired sessions. His ChatGPT plan and limits apply. The saved project key stays available for later.

For a separate task, Alex opens **New chat** again. Before sending the first message he chooses **Project key (paid API)**. This conversation uses the project's default model and bills the project. Its follow-up messages use that same connection.

## Reopen the two conversations

In the web chat, the agent selector identifies each owner conversation as **Codex / ChatGPT** or **Codex / Project key**. Check that label before sending a follow-up. If Alex wants to change the connection, he starts another chat.

The same rule applies in the AgentGate panel in VS Code. A new Codex chat starts on ChatGPT even when the previous chat used the project key. If the subscription needs attention, sign in under **Agents** and keep the draft.

## What Mira sees

Mira signs in to AgentGate with her own account. Under **Agents**, she connects her own ChatGPT account. For her Codex chats this is the only connection. Only Alex can use his subscription and the project key.

Mira can also choose DeepSeek. The owner configures one shared DeepSeek key for the server, and its API usage is billed separately. That arrangement explains why Mira can start a DeepSeek task before connecting ChatGPT.

*Screenshot uses example data.* [AgentGate workflow guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#chat-approvals-and-recovery)
