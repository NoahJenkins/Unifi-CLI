# Dependency updates

## Current path

One workflow handles dependency updates:
`.github/workflows/dependabot-auto-merge.yml` enables squash auto-merge for
Dependabot patch, minor, and GitHub Actions updates. It runs on
`pull_request` because GitHub's default policy for public repositories blocks
`pull_request_target` unless an Actions policy allows it. The job never checks
out pull request code and uses only `GITHUB_TOKEN`; the workflow `permissions`
key is what gives Dependabot a write token on that event. It runs only for a
non-draft pull request into `main` whose author is `dependabot[bot]` and whose
head repository is this one. Major module updates get the `needs-review`
label. It does not approve pull requests. The required checks still control
the merge.

Merges made with `GITHUB_TOKEN` do not start `push` workflows, so CI does not
run on `main` after a Dependabot merge. Nothing deploys on push; releases run
from tags.

Go patch releases need no pull request: `go.mod` declares the minor and
workflows use `setup-go` with `1.27.x` and `check-latest`.

## Failed updates

A failing update cannot merge, because the `ci` check is required. The
maintainer reviews open Dependabot pull requests once a week, outside GitHub
Actions. A fix goes into a separate pull request and not onto the Dependabot
branch, because a push there turns auto-merge back on before anyone reviews the
fix. Major Go module updates wait for the maintainer.

## Retired controllers

The earlier custom recovery and repair controllers and their repository
configuration are removed. Their GitHub App registration is not installed
anywhere and can be deleted in the owner's GitHub developer settings.
