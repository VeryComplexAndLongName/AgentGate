# Contributing

Open a change in a separate Git worktree based on the latest Gitea main. See [the runbook](openspec/README.md). Work in short branches and keep both the UI and API under the same change.

## Verify

```sh
npm ci
npm run diagnose
npm run check
npx playwright install chromium --only-shell
npm run test:ui
```

On a minimal Linux machine install Chromium system dependencies as well. The browser test starts a separate server on 127.0.0.1:18787 with disposable data. Keep that port free. Run `gofmt -w cmd internal web/embed.go` and `npx prettier --write web/src tests playwright.config.ts` before submitting. Rebuild after UI edits so the Go embed sees the new files.

Review permissions, persistence, browser states and the OpenAPI contract. Document test evidence and remaining limits in the Gitea PR. Fetch main again before merging. Integrate changes to the base and rerun checks if it moved. See [publication](docs/publication.md).

See [CI caching](docs/ci.md) for runner setup and tool upgrades.
