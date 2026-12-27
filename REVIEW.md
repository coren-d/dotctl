# REVIEW.md — how changes to dotctl are reviewed

This document is subordinate to the constitution (`governance/constitution.md`). It cannot add an
exception that weakens a constitutional guarantee; where the two disagree, the constitution wins
and the conflict blocks the change (principle 29). Principle numbers below are those fixed when
constitution `v1.0.0` was ratified (DR-008); no later amendment has renumbered them.

## 1. Purpose of human review

dotctl writes into a user's home directory, deploys secrets from a USB drive and trusts remote
content only after verification. A defect here can destroy files or leak keys. Human review exists
so that no change in those areas reaches `master` on an agent's judgement alone.

## 2. Review, approval and execution authorization

These are three different acts; one never implies another (principle 31).

- **Review** — a person reads the change and its evidence and states findings.
- **Approval** — the maintainer merges the pull request personally, after leaving written findings
  on it. No approving review is required: the hosting platform does not let an author approve their
  own pull request.
- **Execution authorization** — explicit permission for an agent or a person to perform an action
  (push, merge, release, run against real resources, access real secrets). It is given per action
  and is never inferred from an approval or from the absence of a prohibition.

## 3. Always-human areas (principle 28)

A change touching any of these areas never merges without a person's review **and** approval:

| Area | Code paths |
|------|------------|
| USB source and protected files | Pending definition (no code yet; depends on the stack) |
| Integrity verification and hash-verification mechanisms | Pending definition |
| Source integrity lockfile (its content) | Pending definition (name, format and location are decided in the specification phase) |
| Mechanism that generates or updates the source integrity lockfile | Pending definition |
| Approval of new hashes and controls that approve new versions of the lockfile | Pending definition |
| Credential loading and handling | Pending definition |
| Destination writes | Pending definition |
| Backups | Pending definition |
| Rollback and recovery | Pending definition |
| Concurrency and TOCTOU protection | Pending definition |
| Signature verification | Pending definition |
| Authorized signing identities | `governance/authorized-signers.md` |
| CI/CD and releases | `.github/workflows/`, `ci/`, `.golangci.yml`, `Justfile`, `go.mod`, `go.sum` (the last three set the toolchain pin, the tool versions and the module hashes the CI gates check). Releases: pending definition (no release process yet) |
| Security controls | Pending definition |
| Constitution and governance policies | `governance/constitution.md`, `governance/definition-of-done.md`, `governance/amendment-log.md`, `governance/decisions.md`, `REVIEW.md` |
| Agent authorizations and execution policies | `.claude/`, `.rsc.json` and the rsc harness configuration (changes to these also follow principle 31) |
| Any mechanism that enforces one of these controls | Same review level as the control it protects |

**Enforcement status:** this list is *documented* only. Required reviewers on the hosting platform
and rsc `risk.raise` rules for these paths are **pending implementation**; they will be added once
the code layout exists. Until then the reviewer applies this list by hand.

## 4. Specific procedures

### 4.1 Source integrity lockfile changes (principles 25, 28, 31)

- The dotctl command that generates or updates the lockfile produces a **proposal**. Generating a
  hash is not approving the content.
- The reviewer checks, for every added or changed hash: which source and file it belongs to, why the
  remote content changed, and that the change was expected.
- An agent never approves a hash it generated, and no lockfile change merges without the
  maintainer's approval.
- A lockfile change made automatically by apply or dry run, or after an integrity error, is
  rejected.

### 4.2 Constitution and governance changes (principles 29, 30, 33)

- Every amendment carries what principle 33 requires: identifier, justification, impact analysis,
  affected principles, controls and documents, migration requirements, and an entry in
  `governance/amendment-log.md`.
- Agents may propose amendments; only the maintainer ratifies them, explicitly.
- A change to governance or to an enforcement mechanism gets the same review level as the control it
  protects.

### 4.3 Wiki mirror update — mandatory step after every merge (principle 30)

The wiki copy `02-DOCS/wiki/sdd/constitution.md` is updated **only after** the change is merged
into `master`, never before and never from a branch.

1. Take the merge commit `C` on `master` and compute `S = sha256(git show C:governance/constitution.md)`.
2. Write the mirror as the Git file, byte for byte, with this header inserted directly after the
   closing `---` of its frontmatter:

   ```markdown
   <!-- mirror-header:start -->
   > Mirror of `governance/constitution.md` at commit `C`, SHA-256 `S`.
   > Git is authoritative; editing this copy has no effect (constitution, principle 30).
   <!-- mirror-header:end -->
   ```
3. Check by hand that all three values are equal:

   ```sh
   git show C:governance/constitution.md | shasum -a 256
   sed '/^<!-- mirror-header:start -->$/,/^<!-- mirror-header:end -->$/d' \
     02-DOCS/wiki/sdd/constitution.md | shasum -a 256
   # and S as written in the header
   ```
4. If they differ, Git prevails: stop work, correct the mirror, and check again.

An automatic check of this procedure is **pending implementation**.

## 5. Evidence required to approve

- Tests written first, passing on macOS and Linux, with coverage ≥ 90 % on changed code
  (principles 2, 4, 5).
- For security-critical changes: integration, regression and adversarial tests for the relevant
  failure scenarios of principle 7.
- Dry-run output for changes to apply behaviour, with no secret in it (principles 10, 27).
- Every commit signed and shown as verified (principle 19).
- The constitution principles the change touches, cited in the pull request.
- New decisions appended to `governance/decisions.md` (principle 32).

## 6. What blocks approval

- Any unresolved constitutional conflict (principle 29).
- An unsigned or unverified commit (principle 19).
- Missing tests, coverage below 90 % on changed code, or tests that touch real personal resources.
- A secret, in full or in part, anywhere in the diff, output, logs or evidence (principle 27).
- A source integrity lockfile change without the maintainer's approval, or a hash approved by the
  agent that generated it.
- An agent approving its own change in an always-human area.
- A wiki mirror that does not match Git (principle 30).
- A Definition of Done item reported as automatically verified when its control is only documented
  or pending implementation.

## 7. Reviewer output

- The summary starts with a count: "3 findings: 1 blocker, 2 nits".
- At most 3 nits per review; further nits are dropped.
- Paths to skip: none yet (no generated or vendored code exists).

## 8. Traceability

- The approval is the maintainer's own merge of the pull request, after the maintainer's written
  findings on it; an approving review is not required.
- Normative decisions are appended to `governance/decisions.md` and change only through a pull
  request. `02-DOCS/wiki/sdd/decisions.md` (the rsc skills' working journal) and RSC Brain are
  context without authority; a decision noted there has no effect until it is merged into
  `governance/decisions.md` (principle 32).
- Agent actions may be recorded for audit outside commit metadata; commits never carry AI
  attribution (principle 20).

## 9. Relation with the Definition of Done

The reviewer checks the change against the Definition of Done (`governance/definition-of-done.md`,
part of the constitution). An item whose automatic control is pending implementation is checked by
hand with evidence attached and is never reported as automatically verified.
