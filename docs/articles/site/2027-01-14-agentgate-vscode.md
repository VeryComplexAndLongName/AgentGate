---
product: agentgate
title: Open a server checkout in VS Code from AgentGate
summary: Use two SSH forwards to edit a remote checkout, then decide whether the editor can use your coding agents.
cover: cover.png
cover_alt: The example workspace shows two VS Code buttons and the repository trust checkbox
---

You found the failing test in a browser chat. Now you want to read the code around the assertion and edit the test. The checkout already lives on your Linux server. How do you open that exact folder in VS Code?

[AgentGate](/agentgate/) can launch a browser editor for the registered workspace. The editor runs on the server and opens in a separate tab. Your laptop needs a browser and an SSH client.

## Add the optional editor

For an existing installation, the administrator uses the installer from the matching, verified AgentGate package. The example uses the standard project root. Check the actual root on your server first.

```sh
bash install-code-server.sh --check /srv/agentgate/projects
sudo bash install-code-server.sh --install /srv/agentgate/projects
curl -fsS http://127.0.0.1:8787/api/v1/health
```

Look for `"editor":true`. The installer downloads code-server and checks its checksum. For a fresh install, use the **Install code-server** option instead. See the [Linux setup guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/linux.md#optional-vs-code-editor) for host requirements and removal.

## Forward two local addresses

On your laptop, replace the original single-forward tunnel with this one. Substitute your SSH login and host.

```sh
ssh -NT -o ExitOnForwardFailure=yes \
  -L 127.0.0.1:8787:127.0.0.1:8787 \
  -L 127.0.0.2:8787:127.0.0.1:8787 user@server
```

Both addresses reach the same private server port. The browser uses the first for AgentGate and the second for the editor. If the editor tab fails to load, check the second forward and allow pop-ups.

## Pick the launch button

![The example workspace shows two VS Code buttons and the repository trust checkbox](cover.png)

Refresh AgentGate and open **Workspaces**. Choose the code icon labeled **Open in VS Code**. Use it to inspect the test and save edits to the checkout mounted at `/project`.

The speech bubbles open **Open in VS Code with agents**. For this launch, AgentGate asks you to authorize the session. Project scripts and extensions in that session can submit paid requests and edit the repository. Use this option only for trusted code.

**Trust this repository in VS Code** starts checked for each account and workspace. Clear it for Restricted Mode. Save your work before changing trust because AgentGate closes your editor sessions for that workspace. Reopen the editor to apply the choice.

With agents enabled, click **AgentGate** in the status bar. Ask the panel to identify the test that covers an expired session. If the turn needs approval, return to AgentGate. The server keeps the conversation and the checkout even after the temporary editor closes.

*Screenshot uses example data.* [AgentGate workflow guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#chat-approvals-and-recovery)
