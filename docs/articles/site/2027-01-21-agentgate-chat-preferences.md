---
product: agentgate
title: From VS Code to web chat with the same agent
summary: Switch between Codex and DeepSeek and check which model and reasoning effort AgentGate restores for each one.
cover: cover.png
cover_alt: The web composer restores DeepSeek V4 Pro and high reasoning effort
---

Mira uses DeepSeek to review a test in the browser. Later she asks Codex to explain a function in VS Code. When she returns to [AgentGate](/agentgate/) on her phone, she wants to start another Codex task without setting everything up again.

The test is simple. Use the same AgentGate account on the same server in all three places. Both coding agents must be available. For Codex, connect ChatGPT under **Agents**.

## Start with DeepSeek

In the browser, open a new chat. Choose **DeepSeek**, then **DeepSeek V4 Pro** and **high** reasoning effort. These values belong to Mira's DeepSeek preference.

![The web composer restores DeepSeek V4 Pro and high reasoning effort](cover.png)

## Change the agent in VS Code

Launch the trusted checkout with **Open in VS Code with agents**. Confirm access and open **AgentGate** from the status bar. The panel starts with Mira's last agent and its saved choices.

Choose **Codex** in a new chat. Pick a model and a supported effort level, such as **low**. The panel saves that selection for Codex. Mira can close the editor and open another workspace on the same server.

## Check the next web chat

On the phone, tap **New chat**. It starts with Codex and its saved choices. Select DeepSeek again and the composer restores V4 Pro and high effort. Each agent has its own pair of settings.

If Mira opens her original conversation instead, it keeps its agent and connection. A model or effort change for a later message updates her preference. If a saved model disappears from the account, AgentGate uses an available default.

A colleague with a different login has a separate set of preferences. Even on the same server, the colleague can choose a different agent for the next chat.

*Screenshot uses example data.* [AgentGate workflow guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#chat-approvals-and-recovery)
