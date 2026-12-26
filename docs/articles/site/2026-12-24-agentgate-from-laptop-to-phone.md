---
product: agentgate
title: Start a coding task on your laptop and check it on your phone
summary: Run a test suite on your own server with AgentGate, shut down the laptop and pick up the same conversation on your phone.
cover: cover.jpg
cover_alt: AgentGate logo beside two blue arches
---

![AgentGate logo beside two blue arches](cover.jpg)

You are about to leave your desk. A small change is ready, but the project's
tests take longer than you have. If the test process runs on your laptop,
shutting it down ends the run. With [AgentGate](/agentgate/), you can start
the task in a browser while the process runs on a machine that stays online.

Try this with a disposable checkout first. The goal is to see the same test
result on two devices without starting the task twice.

## Set up the machine that stays online

Use a Linux machine or VM you control. Follow the
[installation guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/linux.md)
to install the server and configure the worker. The package includes the web
interface. The server holds your checkout and conversation history, and its
CPU runs the tests. You decide how much storage to allocate and where to keep
backups.

Choose Codex or DeepSeek and connect your own account. The agent runs on the
server, but its model requests go to the provider. Those requests can include
your prompt, source files and command output. Use a project you are allowed
to share with that provider and keep credentials out of the checkout.

## Start the task on your laptop

Keep AgentGate on the server's loopback address. After verifying the server's
SSH host key, open a tunnel from your laptop. Replace the example account
and host with your own.

```sh
ssh -NT -o ExitOnForwardFailure=yes -L 127.0.0.1:8787:127.0.0.1:8787 user@server
```

Leave that terminal open. Visit `http://127.0.0.1:8787` in your browser and
sign in as the owner. Register a trusted checkout under the configured project
root.

![Workspace with Add workspace, the summary counts and an empty Workspaces panel](workspaces.png)

In **Workspaces**, select **Use in chat** beside the checkout. Choose your agent and try this prompt.

> Run the project's test suite. Leave the source files untouched. Report the
> command, the exit code and the first failing test, if any.

Check **Tasks** for the launch and note the conversation title. Wait until
the server has accepted the task. A draft in the browser has yet to reach
the server. Once the task starts, you can close the browser and shut down
the laptop. Keep the server running.

## Reopen the conversation on your phone

Use an SSH client with local port forwarding and a separate key for the phone.
Forward local `127.0.0.1:8787` to `127.0.0.1:8787` on the same server. Keep
the tunnel open and visit the same address in the phone's browser.

Sign in with the same AgentGate owner account. Open **Workspace**, select **Conversations** in the
chat panel and choose the conversation you started on the laptop. If the agent needs approval, inspect
the requested action and choose **Allow once** or **Decline**. If the run
finished, compare the reported exit code with the command output.

## What survives a disconnect?

Closing a browser ends your view of the task. The server keeps running and
records the conversation. Restarting the server interrupts active work. If
that happens, inspect the checkout and the last recorded activity before
retrying. The server does not replay the prompt automatically.

For the details of what each device sees, read the
[device switching guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#switch-between-devices).
