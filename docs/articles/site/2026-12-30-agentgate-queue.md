---
product: agentgate
title: Why is my coding task still queued?
summary: Read two entries in AgentGate Tasks and cancel a documentation review without interrupting the tests.
cover: cover.png
cover_alt: Tasks shows queued request 22 above running task 21, each with its own stop button
---

The tests are still running when you notice a stale command in the README. You open a second chat in [AgentGate](/agentgate/) and ask Codex to check the documentation. A minute later the agent still has nothing to say.

Open **Tasks** and leave the filter on **All statuses**. The two rows in this example tell the story.

![Tasks shows queued request 22 above running task 21, each with its own stop button](cover.png)

## Read the two clocks

At 10:13:06, task #21 started the tests in the shop checkout. At 10:14:08, you submitted #22. Times use the browser's local time zone. At 10:14:30 the tests have been running for 84 seconds. The documentation request has waited for 22 seconds.

**Started** and a duration mean the worker has taken the turn. **Submitted** and **Queued** mean the server accepted the request and is holding it. The message on #22 says another operation is still in progress.

The speech bubble beside #21 opens the conversation. Look there for test output. The history list keeps the operation and its timing, while the chat holds the prompt and result.

## Decide whether to keep the request

AgentGate runs one coding turn at a time. Two chats can have separate histories while sharing the same worker. If the documentation review can wait, leave it queued. Sending the prompt again in a third chat would create another request.

Suppose you find the correct command in the build script. Hover over the red square next to #22 and check for **Cancel queued task 22**. Select it and verify that #22 is **Canceled** and #21 is still **Running**. If the row has changed to **Running**, check the chat first. The same control now requests interruption of work already underway.

**Stop all** would also target the test run. For an owner it covers coding turns across accounts and pages.

## What if the tests finish first?

Check the reason on #22 again. A clone or direct Git change can occupy the server. An idle Linux worker can also be waiting for memory, disk space or lower load. If another developer has work waiting, the scheduler rotates between accounts while preserving each person's submission order. A later request from a colleague can run before your second one.

When #22 finishes, open its chat to see which README command the agent found.

*Screenshots use example data.* [AgentGate workflow guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#tasks-and-queue)
