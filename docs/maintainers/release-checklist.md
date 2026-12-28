# Maintainer release checklist

Use this checklist for each release. `vX.Y.Z-rc.N` is a release candidate,
and `vX.Y.Z` is the stable release that promotes an unchanged candidate
commit. Copy the checklist into the release pull request or tracking notes
and record evidence there. Documentation work must not mutate GitHub, tag a
commit, publish a release, or contact a controller.

Release notes live in `docs/releases/<tag>.md`. Each version moves the
`[Unreleased]` section of `CHANGELOG.md` to a dated version heading.

## Pre-merge

- [ ] Confirm the branch contains no API keys, WLAN secrets, credential-store
      exports, controller payloads, live identifiers, generated reports, or
      binaries.
- [ ] Confirm the exact unofficial-project disclaimer appears in README, root
      CLI help, and the candidate release notes.
- [ ] Run formatting, vet, full unit, race, coverage, vulnerability, link,
      Markdown link/command, help, version, and schema checks.
- [ ] Run every fuzz target for 30 seconds and run
      `UNIFI_RELEASE_HOST=1 ./scripts/check-performance.sh` on the designated
      darwin/arm64 host. Record the three-sample medians in the candidate release notes.
- [ ] Run the native keyring round trip on macOS, Windows, and Linux Secret
      Service. Confirm each unique synthetic entry was deleted.
- [ ] Run `go test . -run Release -count=1` to lint the GoReleaser and release
      workflow contract, then `go run ./cmd/release-smoke --all` to cross-build
      and structurally inspect the exact six release targets. Non-native targets
      are not executed by this command; their output states that limitation.
- [ ] Verify searches find no exposed raw-payload flag, classic firewall
      `--ruleset`, network-write `--purpose`, or false stable non-DNS mutation
      claim.
- [ ] Review [Compatibility](../compatibility.md),
      [SECURITY.md](../../SECURITY.md), the `CHANGELOG.md` version section, and
      the candidate release notes in `docs/releases/`.

## Release gates

- [ ] Rebase and ensure hosted CI passes on the unchanged candidate commit.
- [ ] Run GoReleaser 2.17.1 checks and smoke every generated platform artifact.
- [ ] Confirm that every job of the release workflow passed for the exact tag and
      commit. `release_pipeline_test.go` and `cmd/release-smoke` enforce the job
      isolation, permissions, digests, and artifact checks. Any mismatch must
      leave a draft.
- [ ] Confirm the exact-tag preflight binds `RELEASE_TAG` to
      `RELEASE_COMMIT` and
      runs before Syft and GoReleaser and again immediately before publication.
      A missing
      release or an existing draft may proceed; an existing published release,
      malformed response, repository-access failure, authentication failure,
      or unexpected API error must stop the workflow before release mutation.
      After this exact-tag proof, create the draft without `target_commitish`.
      The release API then uses the existing immutable tag and does not require
      the Actions token to modify workflow files when a recovery workflow is
      newer than the qualified release commit.
      Concurrent runs for the same repository and exact ref are serialized and
      never cancel an in-progress release run.
- [ ] If a release run fails before publication, fix and merge the workflow;
      never move or replace the existing tag. Resume the complete workflow
      manually with the existing tag and its exact 40-character commit. The
      resume path must pass the same preflight, independent builds, bundle
      comparisons, six native artifact smokes, provenance, and publisher gates
      as a tag-triggered run. Its signed SLSA predicate must identify both the
      immutable tag commit as the release source and the newer workflow commit
      that defines the recovery build; default dispatch provenance alone names
      only the workflow commit and is insufficient.
- [ ] Run the authenticated read-only live suite with verified TLS, or record
      the explicit `insecure: true` compatibility exception when the authorized
      local controller has a self-signed certificate.
- [ ] Record the actual UniFi Network version used. If 10.4.57 is not tested,
      leave its compatibility status explicitly unverified.
- [ ] After separate explicit approval, run disabled and uniquely named
      lifecycles for A, AAAA, CNAME, MX, TXT, SRV, and forwarded-domain DNS
      policies. Capture every created ID, delete only those IDs, and prove the
      exact baseline is restored.
- [ ] Do not run non-DNS mutations unless a separate dedicated sacrificial
      controller with disposable configuration is available and explicitly
      approved. Never use a production-like controller.

## Publish and post-merge

- [ ] Confirm the release uses the authenticated NoahJenkins GitHub account and
      no release signing key. Record that this is account-controlled, not a
      cryptographically signed or independently approved tag.
- [ ] Merge the reviewed PR after hosted checks.
- [ ] Verify the account-only `v*` ruleset blocks tag creation, update,
      deletion, and non-fast-forward changes except for the NoahJenkins
      account.
- [ ] Verify the protected `release` environment requires the configured
      manual approval and that only the publisher job has write authority.
- [ ] Create and verify the account-controlled `vX.Y.Z-rc.N` tag on the
      unchanged protected main commit. Approve the `release` environment
      deployment only after the verify, smoke, and attest jobs pass. Confirm
      the workflow publishes that exact verified draft.
- [ ] Verify downloaded release artifacts and
      `go install github.com/noahjenkins/unifi-cli/cmd/unifi@vX.Y.Z-rc.N`.
- [ ] Confirm the tagged source install reports `vX.Y.Z-rc.N` while `commit`
      and `build_date` remain `unknown`. Confirm verified archives report
      authoritative full metadata and have matching checksums, CycloneDX SBOMs,
      and provenance.
- [ ] If every candidate gate passes, create account-controlled `vX.Y.Z` on
      the same unchanged source commit with stable release notes in
      `docs/releases/vX.Y.Z.md`. Stable notes must name the exact candidate
      they promote. Verify `prerelease=false`, stable notes, installations,
      checksums, SBOMs, provenance, and final remote tag/rule state.
- [ ] Update compatibility/release notes only with evidence actually produced.
- [ ] Confirm the GitHub repository description is still this exact text:

  `Unofficial CLI for safely managing local UniFi Network controllers. Not affiliated with or endorsed by Ubiquiti.`
