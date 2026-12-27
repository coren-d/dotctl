---
type: decisions
title: dotctl — Decision records
description: Append-only log of significant decisions. Authoritative in Git (constitution, principle 32).
tags: [governance, decisions]
---

# dotctl — Decision records

Append-only. A decision is never rewritten: a revoked or superseded decision is marked by a new
entry that names the one it replaces. The constitution (`governance/constitution.md`) is the
highest-order decision record; these entries cannot override it.

Status values: *Accepted* (a binding human decision), *Proposed* (awaiting a human),
*Superseded by DR-NNN*, *Revoked by DR-NNN*.

## DR-001 — Implementation language stays open

- **Date:** 2026-12-24 · **Status:** Superseded by DR-015
- **Context:** The constitution needs rules before any code; no stack has been evaluated.
- **Decision:** No language, framework, test runner, formatter or linter is chosen. The constitution
  carries only language-independent rules. The stack is chosen later by a MINOR amendment.
- **Alternatives considered:** Go, Rust, Python (shown, none chosen).
- **Consequences:** No code merges before the stack amendment (principle 1).

## DR-002 — Multiple sources; duplicate destinations are a validation error

- **Date:** 2026-12-24 · **Status:** Accepted
- **Context:** The roadmap said "combine sources and resolve conflicts"; constitution principle 14
  makes two sources for one destination fail validation.
- **Decision:** dotctl combines several sources in one run, but two sources providing the same
  destination are a validation error, detected before any destination is modified. Roadmap step 7
  reads: "Combine multiple sources; two sources providing the same destination constitute a
  validation error."
- **Not introduced:** source priorities, precedence, automatic overrides, automatic conflict
  resolution, merge strategies between sources.
- **Consequences:** Conflicts are resolved by editing the manifest, never by dotctl.

## DR-003 — Scope of v1: user configuration (dotfiles)

- **Date:** 2026-12-24 · **Status:** Accepted
- **Context:** Purpose, overview and README said "system configuration", which contradicts the
  confinement of destinations to the home directory (principle 14) and the refusal to run as root.
- **Decision:** dotctl v1 manages user configuration (dotfiles) inside the user's home directory.
  "System configuration" is replaced by "user configuration (dotfiles)" in the purpose, overview,
  README and user profile.
- **Possible future amendment (not a commitment):** managing configuration outside the home
  directory. It is not in the v1 scope, is not on the roadmap, generates no development tasks, and
  would require a constitutional amendment with explicit human ratification.
- **Consequences:** Anything outside `$HOME` (e.g. `/etc`) is rejected by validation in v1.

## DR-004 — Version-controlled source integrity lockfile for S3 and Dropbox

- **Date:** 2026-12-24 · **Status:** Accepted
- **Context:** Remote files from S3 and Dropbox need integrity verification; storing their hashes
  in the manifest was the earlier draft.
- **Decision:** Files from S3 and Dropbox are verified against a SHA-256 recorded in a
  version-controlled source integrity lockfile (principle 25). It is generated or updated only by a
  dedicated dotctl command that produces a reviewable proposal; generating a hash is not approving
  content. Changes require human review and approval. It holds no credentials and no protected
  content, is never updated by apply or dry run, and never accepts new hashes automatically after an
  integrity error.
- **Distinction:** dependency lockfiles (stack pinning, principle 3) are a different mechanism.
- **Deferred to the specification phase:** name, format, schema, location and implementation.
- **Consequences:** Every change in remote content needs a reviewed lockfile change before use.

## DR-005 — Always-human areas extended to the integrity lockfile

- **Date:** 2026-12-24 · **Status:** Accepted
- **Decision:** Principle 28 adds to the always-human areas: the source integrity lockfile, the
  mechanism that generates or updates it, hash-verification mechanisms, and the controls that
  approve new versions of it, plus the other areas listed in principle 28. No agent approves hashes
  it generated or bypasses human review. `REVIEW.md` and the Definition of Done reflect it.

## DR-006 — Git workflow for the constitutional review

- **Date:** 2026-12-24 · **Status:** Accepted
- **Decision:** The review is prepared on branch `docs/constitution-review` and presented as a pull
  request against `master`. `master` stays protected. Neither merging the pull request nor ratifying
  the constitution is authorized by this decision.

## DR-007 — Normative documents are authoritative in Git; the wiki holds a mirror

- **Date:** 2026-12-24 · **Status:** Accepted
- **Context:** The wiki (`02-DOCS/wiki/**/*.md`) lives in RSC Brain and is not in Git. rsc 5.1.1 has
  no supported way to hand a page the brain already holds back to Git, and several rsc skills read
  the fixed path `02-DOCS/wiki/sdd/constitution.md`.
- **Decision:** The authoritative copies are `governance/constitution.md` and
  `governance/decisions.md` in Git. `02-DOCS/wiki/sdd/constitution.md` is a mirror whose header
  records the source commit and the SHA-256 of the Git file. The mirror is updated only after a
  merge into `master` (mandatory step in `REVIEW.md`). If it does not match Git, Git prevails and
  work stops until it is corrected (principle 30). The constitution page in RSC Brain is protected
  by the maintainer.
- **Alternatives rejected:** disconnecting the whole wiki from RSC Brain; keeping the constitution in
  RSC Brain; bypassing the harness with a different `.gitignore` syntax.
- **Pending implementation:** an automatic check that the mirror matches Git.

## DR-008 — Renumbering of the constitution before ratification

- **Date:** 2026-12-24 · **Status:** Accepted (pre-ratification; version stays `v1.0.0 (proposed)`)
- **Correspondence** between the numbering before this review and the resulting one:

| Before | After | Before | After |
|--------|-------|--------|-------|
| 1 | 1 | 14 | 17 |
| 2 | 2 | 15 | 18 |
| 3 | 3 (rewritten) | 16 | 19 (extended) |
| 4 | 4 | 17 | 20 (extended) |
| 5 | 5 | 18 | 21 (extended) |
| 6 | 6 | 19 | 22 (extended) |
| 7 | 8 | 20 | 23 (extended) |
| 8 | 9 (rewritten) | 21 | 24 + 25 (split) |
| 9 | 10 (rewritten) | 22 | 26 |
| 10 | 11 (rewritten) | 23 | 27 (extended) |
| 11 | 12 (rewritten) | 24 | 28 (extended) |
| 12 | 13 (clarified) | 25 | 32 (rewritten) |
| 13 | 14 (unchanged scope, clarified) | — | 7, 15, 16, 29, 30, 31, 33 (new) |

## DR-009 — The wiki decision journal has no normative authority

- **Date:** 2026-12-24 · **Status:** Accepted
- **Context:** Several rsc skills read and append to the fixed path `02-DOCS/wiki/sdd/decisions.md`,
  which lives in RSC Brain, not in Git.
- **Decision:** No mirror of decisions. `02-DOCS/wiki/sdd/decisions.md` is the working journal of the
  skills, without authority, with a header that says so and links to this file.
  `governance/decisions.md` holds the normative decisions and changes only through a pull request; a
  decision has normative effect only when it is recorded here (principle 32).
- **Alternatives rejected:** a mirror of this file in the wiki (the skills would write to it and it
  would stop matching Git).

## DR-010 — Approval is the maintainer's own merge

- **Date:** 2026-12-24 · **Status:** Accepted
- **Context:** The hosting platform does not let an author approve their own pull request.
- **Decision:** A change is approved when the maintainer merges the pull request personally, after
  leaving written findings on it. No approving review is required (`REVIEW.md` §2 and §8).

## DR-011 — Authorized signing identities live in `governance/authorized-signers.md`

- **Date:** 2026-12-24 · **Status:** Accepted
- **Decision:** The identities authorized to sign commits and release tags (principle 19) are listed
  in `governance/authorized-signers.md`, an always-human area (principle 28). The list starts empty;
  only the maintainer fills it.

## DR-012 — Automatic knowledge-sync pushes to `rsc/knowledge` are turned off

- **Date:** 2026-12-24 · **Status:** Accepted
- **Context (observed in `.rsc/knowledge-sync.mjs`, rsc 5.1.1):** knowledge-sync shared `01-TOOLS/`
  (except `_TEMPLATE/`), `02-DOCS/attachments/` and the non-`.md` files under `02-DOCS/wiki/` through
  the remote branch `rsc/knowledge`, with `[skip ci]`, pushing to `origin` (SSH alias
  `coren.github.com`) at the end of each agent turn. Nothing had been pushed: `rsc/knowledge` did
  not exist on the remote.
  - **Unsigned commits:** the copies on `rsc/knowledge` were built with `git commit-tree`, which does
    not sign even with `commit.gpgsign=true` (verified with a probe commit on 2026-12-24).
  - **`git commit --no-verify` on the working branch**, in two places:
    1. `commitLocal()` (line 412), at the end of each turn: the agent's own changes in the shared
       folders, when not on a closed default branch and with no other uncommitted work;
    2. `applyIncoming()` (line 692), before each message: files arriving from
       `origin/rsc/knowledge`, committed as `📥 docs(auto): sync desde rsc/knowledge`.
  - **Conflicts with the constitution:** unsigned commits on the remote (principle 19) and pushes
    without explicit human approval (principle 31). rsc has no finer switch than turning it off.
- **Decision:** knowledge-sync is turned off with `rsc knowledge-sync off`, which writes
  `.rsc/.no-knowledge-sync` and records `knowledge-sync` in the `optOuts` of `.rsc.json`
  (commit `9d10e87`). Sharing `01-TOOLS/` and attachments goes through ordinary pull requests.
- **Not affected:** the synchronization of the wiki pages (`02-DOCS/wiki/**/*.md`) with RSC Brain
  stays active. It runs before the opt-out check (`onTurn()` calls `brainTurn()` first;
  `onRequest()` calls `brainRequest()` before `gitRequest()`), and `.rsc/brain-store.mjs` never
  reads the opt-out marker. The message printed by `knowledge-sync off` ("02-DOCS/ no longer sync")
  is inaccurate on this point.
- **Alternative rejected:** a bounded exception for `rsc/knowledge`, which would have required a
  constitutional amendment to principles 19 and 31.
- **Revisit when:** rsc signs the commits it creates and offers a switch that avoids
  `--no-verify` commits on working branches.

## DR-013 — Definition of Done and Amendment log move to their own governance files

- **Date:** 2026-12-25 · **Status:** Accepted — ratified by the maintainer as PATCH v1.0.1 on 2026-12-25
- **Context:** RSC Brain reports the wiki mirror `02-DOCS/wiki/sdd/constitution.md` as too long
  (21,804 characters). The mirror cannot be shortened in the wiki or in RSC Brain: principle 30
  requires it to match `governance/constitution.md` and REVIEW.md §4.3 updates it only from Git
  after a merge.
- **Decision (proposed):** the Definition of Done moves verbatim to
  `governance/definition-of-done.md` and the Amendment log to `governance/amendment-log.md`. The
  constitution keeps principles 1-33, links both files and states that they remain part of it,
  change only by ratified amendment and fall under the always-human areas. Principle 33 points to
  the log file. Proposed as PATCH (v1.0.1): no guarantee, control or enforcement state changes.
- **Alternatives rejected:** splitting or shortening the page in RSC Brain (breaks principle 30);
  leaving the warning as it is.
- **Consequences:** the mirror drops to about 15,000 characters. The two new files are not mirrored;
  rsc skills that read only `02-DOCS/wiki/sdd/constitution.md` find the Definition of Done through
  the link to `governance/`. `REVIEW.md` §3, §4.2 and §9 point to the new files.

## DR-014 — AMD-v1.1.0: amendment record (principle 33)

- **Date:** 2026-12-25 · **Status:** Accepted — ratified by the maintainer as MINOR v1.1.0 on 2026-12-25
- **Identifier:** AMD-v1.1.0. **Version:** v1.1.0 (MINOR).
- **Justification:** principle 1 requires the stack to be chosen by a MINOR amendment before the
  first code task. Principle 24 admitted two readings for a Git source pinned to a commit without
  a signature; principle 29 blocks work while a constitutional conflict is open.
- **Content:** DR-015 (language and tools), DR-016 (principle 24 clarified, new guarantee for
  pinned commits), DR-017 (Git sources in v1), DR-018 (coverage of changed code).
- **Why MINOR:** principle 1 itself classes the stack choice as MINOR. The never-changed pinned
  commit is an added guarantee. The principle 24 clarification states the original intent
  (DR-016) and removes no guarantee; the v1 limits on Git sources (DR-017) narrow what dotctl
  accepts.
- **Impact analysis:**
  - Unblocks implementation: after ratification, code may merge (principle 1, D1).
  - Fixes the tools that principles 3, 5 and 8 refer to; D5 and D8 name them. Their enforcement
    stays *Pending* until CI exists.
  - Narrows remote sources in v1: no `file://`, no SHA-256 repositories, no signed refs. A user
    with only SHA-256 repositories cannot use them as a source in v1.
  - New controls to build and test: pinned commit never changed (apply, dry run, after an error)
    and SHA-256 rejection during preflight. Both fall under principle 7 (adversarial tests) and
    principle 28 (integrity verification is an always-human area).
- **Principles affected:** 1, 5 and 24 (text changed). 3, 7, 8, 9 and 28 are referenced, not
  changed.
- **Controls affected:** D5, D8 and D22 in `governance/definition-of-done.md` (text changed;
  enforcement unchanged). D1 stays *Pending human approval* until ratification.
- **Documents affected:** `governance/constitution.md`, `governance/definition-of-done.md`,
  `governance/decisions.md`, `governance/amendment-log.md`, `README.md`. `REVIEW.md` is not
  changed: its §3 code paths stay *Pending definition* until code exists. The wiki mirror
  `02-DOCS/wiki/sdd/constitution.md` is updated only after the merge (principle 30, `REVIEW.md`
  §4.3).
- **Migration requirements:** none for code or users: no code exists. After ratification, a
  follow-up pull request records the ratification (status, version, amendment log), sets DR-014
  to DR-018 to *Accepted* and marks DR-001 as superseded through a new entry.
- **Ratification:** ratified explicitly by the maintainer on 2026-12-25 ("Ratificamos la v1.1.0"),
  after merging pull request #5 (merge commit `7fd72ea`) (principles 31 and 33).

## DR-015 — Implementation language and tools: Go 1.27

- **Date:** 2026-12-25 · **Status:** Accepted (AMD-v1.1.0, ratified 2026-12-25) · **Supersedes:** DR-001
- **Decision:** Go, release branch 1.27, using only Go releases supported upstream. The exact
  toolchain version is pinned in the repository, and CI fails when the toolchain in use differs
  from the pin. The `toolchain` line of `go.mod` is only a suggestion (a newer local toolchain
  takes precedence), so the pin is enforced by CI. Initial pin: go1.27.5, the latest stable
  release on 2026-12-25. Every 1.27 release includes the fixes for GO-2026-4970
  (CVE-2026-39822) and GO-2026-4602 (CVE-2026-27139), which affect `os.Root`.
- **Tools:** `go test` (test runner), `gofmt` (formatter), `golangci-lint` (linter),
  `gocover-cobertura` + `diff-cover` (DR-018), go-git v5 (DR-017). Each is pinned to an exact
  version in the repository.
- **Why:** a single static binary for macOS and Linux with no runtime to install; traversal-safe
  file operations in the standard library (`os.Root`); official AWS SDK with SHA-256 checksums;
  race detector and fuzzing in the toolchain. Built for linux and darwin, amd64 and arm64, with
  `CGO_ENABLED=0`: verified locally on 2026-12-25 (statically linked ELF on Linux; only system
  libraries on macOS).
- **Alternatives considered:** Rust (Git library with partial SHA-256 support and no signature
  verification); Python (needs an interpreter or a bundler on the target machine; safe path
  traversal has to be written by hand).
- **Known limits:** `-race` needs cgo, so CI tests run with cgo while released binaries are built
  without it. `os.Root.Chmod`, `Chown` and `Chtimes` are racy on Unix: final permissions are set
  at creation (principles 12 and 23). The Dropbox Go SDK is maintained by Dropbox engineers but
  is "not a formally supported Dropbox product".
- **Revisit when:** branch 1.27 approaches the end of upstream support (when Go 1.29 is released).

## DR-016 — Principle 24: pinned commit or signed ref; pinned commits are never changed

- **Date:** 2026-12-25 · **Status:** Accepted (AMD-v1.1.0, ratified 2026-12-25)
- **Context:** principle 24 v1.0.1 ("Git sources resolve to immutable commit identifiers; signed
  refs are verified against explicitly authorized identities") admitted two readings for a source
  pinned to a commit without a signature. D22 ("immutable commits, authorized signed refs") read
  as if both were mandatory.
- **Decision:** the maintainer confirms the original intent: a Git source is used either at a
  commit pinned in the manifest, verified by matching its identifier and with no signature
  required, or, once supported, at a signed ref verified against authorized identities. The
  draft before the first ratification said "git pinned to a commit or signed ref"
  (pre-ratification amendments of 2026-12-24 in `governance/amendment-log.md`). New guarantee:
  dotctl never changes a pinned commit, in apply, in dry run or after an error. D22 reads
  "pinned commit or authorized signed ref".
- **Alternative rejected:** requiring a signature on every Git source (it was not the intent, and
  go-git v5 verifies only OpenPGP signatures).
- **Consequences:** integrity of a pinned commit relies on its SHA-1 identifier. go-git v5 uses
  `sha1cd`, which detects SHA-1 collision attacks and then produces a different hash, so a
  crafted object does not match the pin.
- **Open point (not decided here):** who approves a change to a pinned commit in the manifest.
  Principle 25 covers this for S3 and Dropbox, not for Git.

## DR-017 — Git sources in v1: SHA-1 repositories, go-git v5, HTTPS and SSH

- **Date:** 2026-12-25 · **Status:** Accepted (AMD-v1.1.0, ratified 2026-12-25)
- **Decision:** in v1, Git sources are SHA-1 repositories reached over HTTPS or SSH through go-git
  v5 (stable line; v5.19.5 on 2026-12-25). `file://` sources are not supported. A SHA-256
  repository is rejected during preflight (principle 9). Signed refs are not supported in v1.
- **Why:** the stable go-git v5 supports clone, fetch, checkout by commit (`CheckoutOptions.Hash`)
  and OpenPGP signature verification, but not SHA-256 repositories (its COMPATIBILITY.md lists
  `object-format` as not supported). go-git v6, which supports SHA-256, is a pre-release
  (v6.0.0-beta.2). The `file://` transport of go-git v5 runs the host's `git-upload-pack`
  (observed locally on 2026-12-25), which would require Git on the target machine.
- **How SHA-256 is detected (verified locally with go-git v5.19.5 and git 2.56.1):** a local
  SHA-256 repository fails to open with `unknown extension: objectformat`. Against a remote
  SHA-256 repository, reading the advertised references fails before any capability is exposed
  (`pkt-line 1: no space after hash`), while a SHA-1 remote advertises `object-format=sha1`. The
  manifest also rejects a commit identifier that is not 40 hexadecimal characters.
- **Known limit:** fetching an exact commit needs the server to advertise
  `allow-tip-sha1-in-want` or `allow-reachable-sha1-in-want`; otherwise the commit must be
  reachable from a fetched ref.
- **Revisit when:** go-git v6 has a stable release.

## DR-018 — Coverage of changed code: gocover-cobertura and diff-cover

- **Date:** 2026-12-25 · **Status:** Accepted (AMD-v1.1.0, ratified 2026-12-25)
- **Decision:** CI produces a Go coverage profile (`go test -coverprofile`), converts it to
  Cobertura XML with `gocover-cobertura` and runs `diff-cover --fail-under=90` against the target
  branch. Both tools are pinned to exact versions; `diff-cover` is installed with hash
  verification (principle 3). `diff-cover` runs only in CI and is not part of the dotctl binary.
- **Evidence:** end-to-end test on 2026-12-25 (go1.27.4, gocover-cobertura v1.6.0, diff-cover
  12.0.0): a change covered at 42 % exited 1 with the missing lines listed; the same change
  covered at 100 % exited 0. File paths matched `git diff` without adjustment.
- **Alternatives considered:** gcov2lcov (LCov; same test result; last release 2024-10-15), kept
  as the fallback if `gocover-cobertura` stops being maintained; an in-house checker built on
  `golang.org/x/tools/cover` (a home-grown gate in an always-human area); go-test-coverage
  (GPL-3.0; compares per-file or per-package breakdowns, not changed lines, so it does not meet
  principle 5).
- **Not yet verified:** merging coverage from integration tests (`go build -cover`,
  `go tool covdata textfmt`) and `-coverpkg=./...` into the same check.

## DR-019 — Skeleton tooling: how each tool is pinned, installed and run in CI and locally

- **Date:** 2026-12-27 · **Status:** Proposed (accepted with the ratification of AMD-v1.1.1, DR-020)
- **Context:** DR-015 and DR-018 chose the tools. Pull request #7 (project skeleton, merge commit
  `b387f61`) decided how each one is pinned, verified and run. The skeleton specification
  deferred recording those choices to a governance pull request.
- **Decision:**
  - **Go toolchain:** `go 1.27.0` and `toolchain go1.27.5` in `go.mod`. CI installs the toolchain
    line with `actions/setup-go`, then sets `GOTOOLCHAIN=local` (after setup-go, which otherwise
    reads the `go` line) and fails when `go env GOVERSION` differs from the pin (principle 1).
  - **gocover-cobertura v1.6.0:** a `tool` directive in `go.mod`, verified through `go.sum`.
  - **golangci-lint v2.16.0:** installed by `ci/install-golangci-lint.sh`, which downloads the
    release over HTTPS only and installs nothing unless the archive matches the SHA-256 recorded
    in the script for that platform. Configuration in `.golangci.yml`: the `standard` linters plus
    `errorlint`, `gosec`, `misspell`, `nolintlint` and `unconvert`, the `gofmt` formatter, no
    limit on reported issues.
  - **diff-cover 12.0.0:** `ci/requirements-diff-cover.txt`, generated with hashes for every
    dependency, installed with `--require-hashes --only-binary :all:` into a virtual environment.
  - **Actions** pinned by full commit SHA: `actions/checkout` v7.0.1, `actions/setup-go` v7.1.0,
    `actions/setup-python` v7.1.0. Workflow permission `contents: read`, `persist-credentials:
    false`, setup-go `cache: false` (no state carried between runs).
  - **Runs:** on every pull request to `master` and every push to `master`, on `ubuntu-26.04` and
    `macos-26`, without fail-fast. Pull request runs share one concurrency group per pull request
    and a new push cancels the old run; each push to `master` has its own group (its commit SHA)
    and is never cancelled.
  - **Coverage base:** `origin/<target branch>` for pull requests, the previous `master` commit
    for pushes. The step fails when the base is empty, all zeros or not a known commit.
  - **Local tasks:** a `Justfile`; `just check` runs the same gates as CI with the same pinned
    hashes, tools installed in `.tools/` (ignored by Git). The build version reaches the shell
    through the `DOTCTL_VERSION` environment variable, never pasted into the command line.
  - **Merge blocking:** `test (ubuntu-26.04)` and `test (macos-26)` are required status checks on
    `master`, bound to the GitHub Actions app (`app_id` 15368), with branches required to be up to
    date before merging (`strict`) (maintainer's decision of 2026-12-27; see DR-020).
- **Why:** principles 1, 2, 3, 5 and 8 require an exact, verified version of every tool, both
  platforms, and checks that block the merge. Every download is checked against a recorded hash
  or `go.sum` before use.
- **Alternatives rejected:**
  - the official golangci-lint action: its newest release was 6 days old and it installs the
    latest patch, not an exact version (principle 3);
  - one concurrency group per ref for pushes: GitHub keeps one pending run per group and replaces
    older ones, so a push to `master` could land without its coverage check;
  - setup-go module cache: state carried between runs;
  - leaving the CI as a non-required check: a red run would not block the merge (principle 5).
- **Known limits:**
  - Every recorded hash (golangci-lint, diff-cover and its dependencies, Go toolchain and modules)
    is trust on first use: it protects against later changes, not against a file already
    compromised when the hash was taken.
  - The Python interpreter that runs diff-cover is pinned to `3.13`, not to a patch release.
  - Runners are selected by label, not by image version. actionlint v1.7.12 does not know the
    `ubuntu-26.04` label; the label works (run 52098716362).
- **Open (not decided here):** whether CI should call the `Justfile` instead of repeating its
  steps; today the two are kept in step by hand.
- **Evidence:** pull request #7; run 52098716362 on `309ea77` green on both platforms (toolchain
  matches the pin, all modules verified, golangci-lint 0 issues, changed code 24 lines at 100 %).
  The tree merged into `master` (`b387f61`) is identical to `309ea77`. Each home-made gate
  (toolchain pin, coverage threshold, tool hash) was shown failing and passing before the merge;
  a three-reviewer panel (correctness, security, tests) closed with 9 findings fixed, 0 open.

## DR-020 — AMD-v1.1.1: amendment record (principle 33)

- **Date:** 2026-12-27 · **Status:** Proposed (pending ratification by the maintainer)
- **Identifier:** AMD-v1.1.1. **Version:** v1.1.1 (PATCH).
- **Justification:** since pull request #7, CI enforces Definition of Done items D2, D3, D5 and D8,
  and the maintainer made its two jobs required status checks on `master`. Their enforcement
  column still says *Pending*, so the Definition of Done no longer records the state of these
  controls.
- **Content:** in `governance/definition-of-done.md`, the enforcement of D2, D3, D5 and D8 goes
  from *Pending* to *Implemented*, naming the mechanism and the evidence (DR-019). D3 records that
  the Python interpreter running diff-cover is pinned to a minor release only.
- **Why PATCH:** no principle text changes and no criterion text changes; no guarantee is added,
  removed or weakened. Only the enforcement column, which records the state of each control,
  changes.
- **Impact analysis:**
  - `verify` and reviewers treat D2, D3, D5 and D8 as automatically verified; hand-made evidence
    for them is no longer required.
  - A red CI run blocks the merge into `master`.
  - Renaming the CI jobs or changing the runner matrix changes the status check names: branch
    protection must be updated in the same change, or every merge stays blocked. Both are
    always-human areas (principle 28).
- **Principles affected:** none changed. Referenced: 2, 3, 5, 8, 28 and 33.
- **Controls affected:** D2, D3, D5 and D8 (enforcement only).
- **Documents affected:** `governance/definition-of-done.md`; `governance/constitution.md`
  (version line and pending-ratification note only); `governance/amendment-log.md`;
  `governance/decisions.md` (DR-019, DR-020). `REVIEW.md` changes in the same pull request
  (§3 CI/CD paths and the note on principle numbers) but is not part of the constitution. The wiki
  mirror `02-DOCS/wiki/sdd/constitution.md` is refreshed after each merge that changes
  `governance/constitution.md` (principle 30, `REVIEW.md` §4.3).
- **Migration requirements:** none for code or users. Before this amendment merges, the
  maintainer configures the required status checks (done on 2026-12-27 through the GitHub API;
  read back the same day: only `required_status_checks` changed, signed commits still required). After ratification, a follow-up pull request sets the status to ratified,
  removes "(proposed)" and the pending note, sets DR-019 and DR-020 to *Accepted* and appends the
  ratification row to the amendment log.
- **Ratification:** pending. Only the maintainer ratifies, explicitly (principles 31 and 33).
