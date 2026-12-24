---
product: agentgate
title: Can my server handle another coding task?
summary: Compare two AgentGate resource readings and learn when a Linux worker waits for memory, disk space or lower load.
cover: cover.png
cover_alt: One agent run profile before a build with 4.50 GiB available memory and 15 percent load
---

A build is running on the same VM as [AgentGate](/agentgate/). You want Codex to review the build scripts. The request is queued. Should you wait for the worker or give the server more memory?

Start with **Tasks**. If another coding turn is running, the next one has to wait regardless of how much RAM you have. For this example, the build runs in a separate terminal and the worker is idle.

## Take a baseline

As the owner, open **Resources**, select **One agent run** and click **Check**. Keep the profile fixed for both readings. In this example the server has four logical CPUs and 8 GiB of RAM.

![One agent run profile before a build with 4.50 GiB available memory and 15 percent load](cover.png)

At 10:14:30 the **Detected** column shows 4.50 GiB available, 12 GiB free on the checkout volume and 15% load. **Required** gives planning estimates for the selected profile. The 1.80 GiB disk estimate assumes all the listed packages are installed.

## Repeat the check while the build runs

![During the build, CPU load reaches 91 percent and available memory falls to 1.75 GiB](during.png)

Two minutes later, the same machine has 1.75 GiB available and 10 GiB of free disk space. Load has risen to 91%. The RAM and CPU rows both say **Check**. Which one explains the wait?

On Linux the queue checks three limits before dispatching a turn.

- **Memory** - Codex needs 2560 MiB available and DeepSeek needs 2048 MiB. The example has 1792 MiB available, below both limits.
- **Disk** - the checkout volume needs at least 512 MiB free. The example has plenty of room.
- **Load** - the one-minute load average must be below the number of logical CPUs. On four CPUs, 91% corresponds to about 3.64. The profile warns at 85%, but this reading is still below the queue limit of 4.

## Check the result

Look for a memory message on the queued row. Once the build releases enough RAM, AgentGate can start the turn without another submission. It retries blocked turns every five seconds. The health panel refreshes every minute, so use **Check** for a fresh comparison.

These thresholds include a reserve. A large build can still need more memory after launch. If the same delay recurs, compare available RAM across several builds before resizing the VM.

*Screenshots use example data.* [AgentGate workflow guide](https://github.com/VeryComplexAndLongName/AgentGate/blob/main/docs/workflows.md#tasks-and-queue)
