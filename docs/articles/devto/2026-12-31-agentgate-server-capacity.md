---
title: Can my server handle another coding task?
published: false
description: Compare two AgentGate resource readings and learn when a Linux worker waits for memory, disk space or lower load.
tags: opensource, selfhosted, ai, devops
cover_image: https://openspec-ui.dev/static/img/articles/agentgate-server-capacity/cover.png
canonical_url: https://openspec-ui.dev/articles/agentgate-server-capacity/
---

*First published on [openspec-ui.dev](https://openspec-ui.dev/articles/agentgate-server-capacity/).*

A four-core VM shows a CPU warning at 91% load. The queued Codex turn says it is waiting for memory. Both readings can be right.

Here is a way to reproduce the comparison on your own Linux server with AgentGate.

## Make the two readings comparable

Open **Resources** as the owner. Choose **One agent run** and press **Check** before starting a build. Record the time and the values in **Detected**.

![One agent run profile before a build with 4.50 GiB available memory and 15 percent load](https://openspec-ui.dev/static/img/articles/agentgate-server-capacity/cover.png)

In this example, the idle machine has 4.50 GiB available. Start the build in a separate terminal, wait until the compiler is busy and check the same profile again.

![During the build, CPU load reaches 91 percent and available memory falls to 1.75 GiB](https://openspec-ui.dev/static/img/articles/agentgate-server-capacity/during.png)

Look at the second number in the RAM row. Total memory stayed at 8 GiB. Available memory fell to 1.75 GiB. That is 1792 MiB, which explains the wait for either supported agent.

## Read the queue message alongside the table

The **Required** column describes a planning profile. The scheduler has its own Linux checks.

| Reading during the build | Dispatch check | Result |
| --- | --- | --- |
| 1.75 GiB available | 2560 MiB for Codex or 2048 MiB for DeepSeek | Wait |
| 10 GiB free | At least 512 MiB on the checkout volume | Enough |
| 91% load on four CPUs | One-minute load below 4 | Enough |

The CPU percentage is the one-minute load average divided by logical CPU count. At 91% that gives about 3.64. The planning profile wants less than 85%, so it flags the row earlier.

Now open **Tasks**. If the reason mentions a current operation, look for a running turn or an active clone or Git change first. AgentGate runs one coding turn at a time, even if you select the two-run planning profile.

If the row mentions memory, check again after the compiler exits. The scheduler retries every five seconds. The health display updates every 60 seconds, so the turn may start before the numbers on screen change.

*Screenshots use example data.* [AgentGate workflow guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#tasks-and-queue)
