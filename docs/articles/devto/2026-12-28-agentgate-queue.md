---
title: Why is my coding task still queued?
published: false
description: Read two entries in AgentGate Tasks and cancel a documentation review without interrupting the tests.
tags: opensource, selfhosted, ai, devops
cover_image: https://openspec-ui.dev/static/img/articles/agentgate-queue/cover.png
canonical_url: https://openspec-ui.dev/articles/agentgate-queue/
---

*First published on [openspec-ui.dev](https://openspec-ui.dev/articles/agentgate-queue/).*

Did the second prompt reach your server? When one chat is running tests and the other is silent, look for one word in AgentGate's **Tasks**.

![Tasks shows queued request 22 above running task 21, each with its own stop button](https://openspec-ui.dev/static/img/articles/agentgate-queue/cover.png)

**Submitted** is the word I was looking for. In this example you asked the second chat to compare the README with the project's test script. The server recorded that request as #22 at 10:14:08. It already had #21 running since 10:13:06.

## Try it with two read-only requests

1. Open a chat in a trusted checkout. Ask the agent to run the existing tests and report the first failure without editing files.
2. While the tests run, use the plus button to start another conversation. Ask which command the README gives for running those tests.
3. Open **Tasks**. Find the two IDs and read the reason under the queued one. Use the speech bubble beside the test run to check its progress.

The second conversation matters. AgentGate refuses another message in an active conversation. An independent conversation can join the shared queue, which holds up to 32 waiting turns. The server still runs just one coding turn at a time.

## Cancel the right one

Imagine the first chat prints the exact command you needed. Check that the second request still says **Queued**. Hover over its square button and verify the ID in **Cancel queued task 22**. Cancel that row and watch the first task continue.

If the tooltip now says **Stop task 22**, the worker has already started it. Check what it did before deciding to interrupt it. **Stop all** reaches every visible coding turn, including other users' turns when you are the owner.

If you keep the request, watch the reason change after the tests finish. The next turn might belong to another account, or the Linux server might need more available memory. That distinction tells you whether to wait for a colleague or open **Resources**.

*Screenshots use example data.* [AgentGate workflow guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#tasks-and-queue)
