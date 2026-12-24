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
