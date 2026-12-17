# Security

Run the preview as an unprivileged user on a trusted single-user host. Use a private data directory. A local process can access every endpoint. Do not expose the port through a proxy, tunnel or public network. Host and Origin checks are browser safeguards, not authentication.

The catalog stores absolute paths and preferences in SQLite. Discovery only resolves executable names. It never authenticates to a provider. Registration checks path existence but grants no execution privileges. Do not use the catalog as an authorization decision.

Report security problems privately to the maintainer. Omit credentials, project contents, account identifiers and database files. Do not include secrets in public issues or screenshots.
