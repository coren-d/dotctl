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

- **Date:** 2026-12-24 · **Status:** Accepted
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
