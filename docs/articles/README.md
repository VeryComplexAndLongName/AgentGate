## AgentGate editorial calendar

Use the checked Gitea workflow for content. The homepage reads the published
GitHub tree and proposes the import for review. Merge and deploy the homepage
proposal before the first scheduled date. The site uses UTC dates and honors
editorial holds, rescheduling and existing publication records.

1. Write `site/YYYY-MM-DD-agentgate-topic.md` with `product: agentgate`, a title,
   summary, cover filename and cover alternative text. Put media under
   `site/agentgate-topic/`. Use a unique slug across both products.
2. For dev.to, add `devto/YYYY-MM-DD-agentgate-topic.md` with a title,
   `canonical_url: https://openspec-ui.dev/articles/agentgate-topic/` and the
   complete channel text. Use absolute public URLs for images.
3. For LinkedIn, add `linkedin/YYYY-MM-DD-agentgate-topic.md` with a heading,
   the canonical link, an attachment line naming `docs/articles/site/agentgate-topic/cover.jpg`
   and a `## Post` section. The publisher uploads the local cover.
4. Choose each channel date independently. The timers wait for the public
   parent in the feed and the existing delay before posting. Hacker News and
   community notes use the same dated layout for manual posting.

The first walkthrough is included for continuity. Adding a channel file is
an editorial decision to schedule that piece.

### AgentGate series

The site and dev.to use the same UTC date for each topic. The dev.to publisher
waits for the public article and the existing delay. The first walkthrough
went live on 2026-12-24.

| Date | Topic |
| --- | --- |
| 2026-12-28 | [AgentGate queue](site/2026-12-28-agentgate-queue.md) |
| 2026-12-31 | [AgentGate server capacity](site/2026-12-31-agentgate-server-capacity.md) |
| 2027-01-04 | [AgentGate separate projects](site/2027-01-04-agentgate-separate-projects.md) |
| 2027-01-07 | [AgentGate openspec check](site/2027-01-07-agentgate-openspec-check.md) |
| 2027-01-11 | [AgentGate pr review](site/2027-01-11-agentgate-pr-review.md) |
| 2027-01-14 | [AgentGate vscode](site/2027-01-14-agentgate-vscode.md) |
| 2027-01-18 | [AgentGate codex connection](site/2027-01-18-agentgate-codex-connection.md) |
| 2027-01-21 | [AgentGate chat preferences](site/2027-01-21-agentgate-chat-preferences.md) |

When moving an unpublished article, check editorial decisions and channel
publication records first. Keep its slug and move the dated site and companion
files together. Coordinate the same renames in the homepage repository. The
importer rejects two dates for a single slug, and companion history uses the
full filename. Leave published files in place.
