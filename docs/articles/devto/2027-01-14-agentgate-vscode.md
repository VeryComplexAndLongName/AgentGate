---
title: Open a server checkout in VS Code from AgentGate
published: false
description: Use two SSH forwards to edit a remote checkout, then decide whether the editor can use your coding agents.
tags: opensource, selfhosted, ai, devops
cover_image: https://openspec-ui.dev/static/img/articles/agentgate-vscode/cover.png
canonical_url: https://openspec-ui.dev/articles/agentgate-vscode/
---

*First published on [openspec-ui.dev](https://openspec-ui.dev/articles/agentgate-vscode/).*

The AgentGate page works through SSH. You click the VS Code icon and the new tab cannot connect. Before reinstalling anything, compare the address in the editor tab with the one in the original tab.

## Check the tunnel

The optional editor uses a separate browser origin. In the default setup AgentGate uses `127.0.0.1:8787` and VS Code uses `127.0.0.2:8787`. Both go to the same loopback port on the VM.

If you started SSH with one forward, stop that tunnel and start it again with both.

```sh
ssh -NT -o ExitOnForwardFailure=yes \
  -L 127.0.0.1:8787:127.0.0.1:8787 \
  -L 127.0.0.2:8787:127.0.0.1:8787 user@server
```

If the buttons themselves are missing, have the administrator check for `"editor":true` in the health response. The [Linux guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/linux.md#optional-vs-code-editor) covers the optional code-server installation.

## Check what you opened

![The two editor controls in Workspaces](https://openspec-ui.dev/static/img/articles/agentgate-vscode/cover.png)

I use the code icon for a quick edit. It opens the selected checkout at `/project`. The editor home is temporary, so I save changes inside the checkout.

For a chat beside the file, I choose **Open in VS Code with agents** using the speech bubbles and confirm access. This option requires a trusted repository. The trust checkbox defaults to on for each account and workspace. I clear it for unfamiliar code and reopen the editor in Restricted Mode.

Agent access is a separate decision. Scripts and extensions can use the authorized session to make paid requests and edit files. Once I have approved a trusted session, **AgentGate** in the status bar opens the bundled panel. I can also run **AgentGate: Open Agent Chat** from the command palette.

Try asking the panel to locate a test. Then open the conversation in AgentGate. The same server queue handles the request, and the web chat is where you can respond to approval prompts.

*Screenshot uses example data.* [AgentGate workflow guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#chat-approvals-and-recovery)
