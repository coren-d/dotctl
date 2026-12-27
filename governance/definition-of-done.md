---
type: governance
title: dotctl — Definition of Done
description: The merge bar every change passes. Part of the constitution.
tags: [governance, constitution, dod]
---

# dotctl — Definition of Done

Part of the constitution (`governance/constitution.md`): it changes only by ratified amendment
(principle 33). This is the merge bar `verify` runs against.

A change ships only when every applicable item holds. **Control:** A = automatic check ·
E = documentary evidence · R = human review · H = explicit human authorization.
**Enforcement** is the state of the control itself, not of the rule: *Pending* = pending
implementation (the item is checked by hand with evidence until then, and never reported as
automatically verified) · *Documented* = defined in writing only · *Implemented* = a mechanism exists.

| # | Criterion | Principles | Control | Enforcement |
|---|-----------|-----------|---------|-------------|
| D1 | Stack selected by ratified amendment before any implementation | 1 | H | Implemented (AMD-v1.1.0 ratified by the maintainer on 2026-12-25) |
| D2 | Works and is tested on macOS and Linux | 2 | A | Implemented (CI job matrix on `ubuntu-26.04` and `macos-26`; required status checks `test (ubuntu-26.04)` and `test (macos-26)` on `master`; PR #7, run 52098716362) |
| D3 | Dependencies reproducible; lockfiles committed | 3 | A | Implemented (`go.sum` committed; CI runs `go mod verify` and `go mod tidy -diff`; golangci-lint and diff-cover installed only after SHA-256 verification; actions pinned by commit SHA; required status checks `test (ubuntu-26.04)` and `test (macos-26)` on `master`; PR #7, run 52098716362). The Python interpreter that runs diff-cover is pinned to 3.13, not to a patch release (DR-019) |
| D4 | TDD: a failing test precedes each behaviour change | 4 | E, R | Documented |
| D5 | Line coverage ≥ 90 % on changed code (Cobertura profile checked by `diff-cover`) | 5 | A | Implemented (CI: `go test -coverprofile`, `gocover-cobertura`, `diff-cover --fail-under=90` against the target branch, failing when that base is unknown; required status checks `test (ubuntu-26.04)` and `test (macos-26)` on `master`; PR #7, run 52098716362) |
| D6 | No real personal resources in tests | 6 | A, R | Pending |
| D7 | Security-critical integration, regression and adversarial tests | 7 | A, R | Pending |
| D8 | Formatter and linter clean (`gofmt`, `golangci-lint`) | 8 | A | Implemented (CI: `gofmt -l` and golangci-lint v2.16.0 with `.golangci.yml`; required status checks `test (ubuntu-26.04)` and `test (macos-26)` on `master`; PR #7, run 52098716362) |
| D9 | Manifest validation and preflight finish before any mutation | 9 | A | Pending |
| D10 | Dry run is inert and matches apply under the same inputs and state | 10 | A | Pending |
| D11 | Recoverable backup before any destructive operation | 11 | A | Pending |
| D12 | Atomic per-file writes; safe temporary files | 12 | A | Pending |
| D13 | Idempotency | 13 | A | Pending |
| D14 | Destination confinement; duplicate destinations rejected; no execution; no root | 14 | A | Pending |
| D15 | Recovery and rollback; partial failures reported, never reported as success | 15 | A, R | Pending |
| D16 | Concurrency and TOCTOU protection | 16 | A, R | Pending |
| D17 | On a branch, merged via PR | 17 | A | Implemented (branch protection on master: pull request required) |
| D18 | Gitmoji + Conventional Commits | 18 | A | Implemented (rsc hook, local) |
| D19 | Commits and release tags signed and verified against authorized identities | 19 | A, E | Implemented for commit signing (branch protection requires signed commits; identities listed in `governance/authorized-signers.md`); release tag signing pending |
| D20 | Human authorship, no AI attribution | 20 | R | Documented |
| D21 | Protected files: USB only, verified before mutation, restrictive permissions, backups confined and retained | 21-23 | A, R | Pending |
| D22 | Remote sources: pinned commit or authorized signed ref; pinned commits never changed by dotctl; SHA-256 Git repositories rejected in preflight; TLS on | 24 | A | Pending |
| D23 | Source integrity lockfile verification | 25 | A | Pending |
| D24 | Lockfile changes approved by a human; no self-approved hashes | 25, 28, 31 | H | Documented (`REVIEW.md`); lockfile not yet specified |
| D25 | Credentials only from authorized sources, never persisted | 26 | A, R | Pending |
| D26 | No secret exposed, in full or in part | 27 | A, R | Pending |
| D27 | Always-human areas reviewed and approved by a person | 28 | R, H | Documented (`REVIEW.md`); required reviews pending |
| D28 | Constitutional compliance; no unresolved constitutional conflict | 29 | R | Documented |
| D29 | Wiki mirror matches Git; updated only after merge | 30 | E, R | Documented; automatic check pending |
| D30 | Agents act only under authorized execution policies | 31 | H, R | Documented |
| D31 | Significant decisions recorded in `governance/decisions.md` through a pull request | 32 | E | Documented |
| D32 | Amendments follow principle 33 and are ratified by a human | 33 | H | Documented |
