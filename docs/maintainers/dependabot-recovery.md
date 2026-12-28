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
workflows use `setup-go` with `1.27.x` and `check-latest`. See
[CONTRIBUTING.md](../../CONTRIBUTING.md) for the full policy.

## Retired recovery controller

The custom Dependabot recovery and repair controller was the earlier merge
path. Its scripts (`.github/scripts/`), agent prompts and validator image
(`.github/opencode/`), the `Copilot runtime check` workflow, and the
`Dependabot policy tests` CI job were removed in #64. No workflow ran that
code after the auto-merge workflow replaced it in #53. Its design history
stays in git history and `docs/superpowers/`.

## Retired GitHub configuration

On 2026-10-30, after #64 merged, the owner removed the controller's repository
configuration: the four `DEPENDABOT_*` repository variables, the
`dependabot-controller` and `dependabot-dispatch` environments and their
secrets, state issue #47, and the dedicated GitHub App installation on this
repository. `Dependabot Merge Gate` was not a required check. The App
registration itself is not installed anywhere and can be deleted in the
owner's GitHub developer settings.

## Shared pr-repair controller

`.github/workflows/pr-repair.yml` calls the shared controller
`NoahJenkins/.github/pr-repair` at the pinned v1.1.1 commit. Policy is
`.github/pr-repair.json` on the default branch. The plan job reads that file
from the default branch and fails when it is missing.

It does not merge original Dependabot pull requests;
`dependabot-auto-merge.yml` keeps that role. It repairs failing Go module
updates (patch and minor, or a security major) and GitHub Actions updates, and
it merges only its own validated replacement pull requests after the `ci`
check and an independent review on the exact head. The `ci` check is the
single status from `.github/workflows/ci.yml`.

Model edits are limited to `cmd/unifi`, `internal/cli`, `internal/render`,
`internal/apperr`, and `internal/fileutil`. Client, credential storage,
private files, domain, plan, live-test code, schemas, scripts, `go.mod`, and
`go.sum` stay protected, per the decision boundaries in `AGENTS.md`. Candidate
checks run `go vet ./...` and `go test ./...` in a credential-free
`golang:1.27.5-bookworm` container.

Repair uses `openai/gpt-6-luna` and review uses `deepseek/deepseek-v4-flash`
through Vercel AI Gateway (`AI_GATEWAY_API_KEY`). Scheduled and CI-triggered
runs start no runner until `PR_REPAIR_APP_ID` is set; a manual dispatch still
runs and reports the missing App. The plan job also needs
`PR_REPAIR_APP_PRIVATE_KEY`, and it only writes when `PR_REPAIR_ENABLED=true`.
`GO_TOOLCHAIN_PR_TOKEN` and `DEPENDABOT_METADATA_TOKEN` are not read by any
workflow and can be deleted.
