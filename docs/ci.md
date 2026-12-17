# Shared runner cache

The hppmcp-pr label selects existing development workers. Keep verification on this pool. A cold browser image can take longer than a short slot permits. Each Docker engine retains its Playwright image locally. The Playwright tag must match the pinned @playwright/test version.

Each worker mounts its own ci-package-cache volume at /ci-cache. AgentGate uses only /ci-cache/agentgate. The dist directory holds the official Linux amd64 archives for Node.js and Go. scripts/ci-tools.sh compares each archive with a pinned digest before extracting to a fresh container directory. A missing or corrupt file triggers a verified replacement. Keep Go aligned with go.mod and update filenames and SHA-256 values together from the official release listings.

The npm, go-mod and go-build directories hold package content, Go modules and compilation outputs. npm ci recreates node_modules from the lock file and prefers local packages. go mod verify checks the downloaded modules. Go tests use -count=1. Browser tests always start a fresh service and database.

A warm run logs two cache hits. To test offline, run the image with networking disabled against the same volume and checkout, source scripts/ci-tools.sh, then run npm ci --offline --no-audit and GOPROXY=off go mod download. A cold volume, an evicted image, changed dependency versions or updated tools can require downloads. Repository checkout and runner actions still need network access.

Caches are writable by trusted jobs on the same worker. Keep untrusted code and credentials out of these jobs. No host configuration, new daemon or runner registration is required.
