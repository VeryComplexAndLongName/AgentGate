---
title: How to shut down your laptop and check a running test suite from your phone
published: false
description: Run a coding task on your own Linux server with AgentGate, then reopen the same conversation from your phone over SSH.
tags: selfhosted, opensource, ssh, ai
cover_image: https://openspec-ui.dev/static/img/articles/agentgate-from-laptop-to-phone/cover.jpg
canonical_url: https://openspec-ui.dev/articles/agentgate-from-laptop-to-phone/
---

*First published on [openspec-ui.dev](https://openspec-ui.dev/articles/agentgate-from-laptop-to-phone/).*

You have ten minutes before you leave. The test suite takes thirty. You could
leave the laptop open, or run the tests on a machine that will still be online
when you get home.

With [AgentGate Workbench](https://github.com/VeryComplexAndLongName/AgentGate),
you can ask a coding agent to run the tests on your server, shut down the
laptop and open the same conversation on your phone. The interesting part is
what happens if the agent needs approval while you are away.

## What stays on the server?

The server holds the checkout, conversation history and task queue. It runs
the commands and serves the web interface. Each device connects through its
own SSH tunnel.

For this example, use a disposable checkout on a Linux machine you control.
Follow the [installation guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/linux.md)
and sign in as the AgentGate owner. Connect Codex with your ChatGPT account
or configure DeepSeek with your own API key.

The agent runs on your server. Model requests can include prompts, source
code and command output, so choose a project you can share with your provider.

## Start the run on your laptop

Keep the AgentGate listener private. Verify the server's SSH host key and
replace `user@server` with your own SSH account and host.

```sh
ssh -NT -o ExitOnForwardFailure=yes -L 127.0.0.1:8787:127.0.0.1:8787 user@server
```

Leave the tunnel open and visit `http://127.0.0.1:8787` in your browser.
Select **Add workspace** to register the checkout. In **Workspaces**, choose **Use in chat** and select your agent.

![AgentGate Workspaces with the Add workspace button](https://openspec-ui.dev/static/img/articles/agentgate-from-laptop-to-phone/workspaces.png)

Try a prompt with a result you can verify.

> Run the project's test suite. Leave the source files untouched. Report the
> command, the exit code and the first failing test, if any.

Note the conversation title. Open **Tasks** and wait for the run to start.
An unsent draft lives in your browser. Once the server accepts the task,
you can shut down the laptop. Keep the server running.

## Pick up the same conversation on your phone

Use an SSH client that supports local forwarding and a separate key for
the phone. Forward `127.0.0.1:8787` on the phone to `127.0.0.1:8787` on the
same server. Keep that tunnel open.

Open the same address in the phone's browser. Sign in with the same AgentGate
account. In **Workspace**, open **Conversations** in the chat panel and select your conversation.

If the agent is waiting for approval, inspect the command and choose
**Allow once** or **Decline**. If the run has finished, compare its exit code
with the command output. Either way, you can pick up where you left off
without sending the prompt again.

## What if the server restarts?

Closing a browser disconnects that device. Restarting the server interrupts
active work. Check the last recorded activity and the checkout before
retrying. AgentGate keeps the conversation and leaves the decision to retry
to you.

For a breakdown of what follows you between devices, see the
[device switching guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#switch-between-devices).
