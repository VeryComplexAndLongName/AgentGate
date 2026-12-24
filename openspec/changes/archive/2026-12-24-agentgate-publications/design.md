## Context

GitHub hosts the checked tree. The website consumes dated records from that tree.

## Decisions

Use the existing release history format with a public revision link. Avoid a second publishing pipeline on GitHub and avoid using the server source as a web API. A recording command reads the checked version commit and adds one note before publication.

Use the same dated Markdown layout as the Workbench articles. Keep social credentials and timers on the homepage host.
