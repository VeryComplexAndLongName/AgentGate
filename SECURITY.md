# Security

Run on a trusted host with private loopback access over SSH. Use the same trusted port on the client and server. Avoid unrelated services on the same loopback host because cookies are scoped by host and path across ports. No public HTTP or shared proxy. Restrict local accounts, SSH forwarding and private data directories. Use unique passwords. A setup code enrolls one owner. Change your password to revoke all existing sessions. Sessions expire after seven days. The owner may disable or delete viewers. They can see paths and installed tools.

Only the owner can use the ChatGPT account. Never share credentials, device codes or private keys. Use a dedicated Codex profile and trusted configuration without API overrides or external tools. Local mode inherits the CLI user's file permissions. Prefer the separate service identities in the Linux deployment guide. Treat the worker and its repositories as a single trust domain. Workspace write restrictions do not isolate file reads across projects. Review commands before granting permission. Agent activity can send project contents to the provider and approval can expand access. Do not put unrelated secrets in the worker home.

SQLite contains salted password hashes, session digests, paths, prompts, command output, decisions, replies and diffs. The CLI separately retains credentials and session data. Protect backups and keep them outside the project root. Interrupted tasks may have modified files. Check status and diffs before retrying.

Report security problems privately to the maintainer. Omit credentials, project contents, account identifiers and database files. Do not include secrets in public issues or screenshots.
