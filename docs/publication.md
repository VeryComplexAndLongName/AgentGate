# Publishing checked results

## Release history

For a version bump, commit the matching server and OpenAPI versions first.
From that clean checkout run `npm run release:note -- "Describe the user-visible change"`.
Commit the resulting release-history.json in the same PR. The command records
the current revision and its timestamp. Quality rejects a missing, duplicate
or inconsistent version. A documentation-only publication needs no new entry.
After the checked tree reaches GitHub, the homepage reads this history on its
next scheduled sync. See [the editorial calendar](articles/README.md).

Gitea owns branches, changes, review and CI. The GitHub repository is a publication target. Configure origin for Gitea and github for VeryComplexAndLongName/AgentGate. Never put tokens in either URL.

After the Gitea PR passes, fetch the base again, integrate any new commits and rerun checks before merging. Wait for Quality on the exact Gitea main commit. Inspect the complete history to be published for secrets and private infrastructure details.

Run `node scripts/prepare-publication.mjs` with GITEA_URL and GITEA_TOKEN set in the environment. The dry run checks CI and the previous snapshot. After reviewing the range, add `--publish` to push the branch and create the draft PR via GitHub CLI. If retrying after an interruption, check for an existing PR first.

Publish that commit to a temporary GitHub branch. Open a publication-only PR into protected main. Do not edit the source or run a second development pipeline there. GitHub requires resolved threads, forbids force pushes and deletion, and preserves Gitea commits through a merge commit.

Before each publication, fetch both remotes. Check that the previous Gitea snapshot is an ancestor of the new one and that the GitHub merge result has the exact tree of the checked Gitea commit. Stop on divergence. Fetch both heads again immediately before merging. Verify the tree IDs again after publication and remove the temporary branch.

```sh
git fetch origin main
git fetch github main
git merge-base --is-ancestor origin/main github/main
git diff --exit-code origin/main github/main
```

These last two checks are for the completed publication. GitHub has a publication merge commit, so its branch tip differs. The checked source commit is reachable and the file trees must match. No personal access token or shared mirror key is stored in this repository.
