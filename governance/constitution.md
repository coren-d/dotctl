---
type: constitution
title: dotctl — Constitution
description: The non-negotiable principles every rsc-sdd phase obeys.
tags: [sdd, constitution]
timestamp: 2026-12-24T18:25:27Z
topic: sdd
status: ratified
version: v1.0.0
---

# dotctl — Constitution

> Version: v1.0.0 · Ratified: 2026-12-24 · Last amended: 2026-12-24
> The non-negotiable principles every rsc-sdd phase obeys. The authoritative copy is
> `governance/constitution.md` in Git; `02-DOCS/wiki/sdd/constitution.md` is a mirror (principle 30).
> Stack mechanics will live in `02-DOCS/wiki/stack/*` once a stack exists; this file ratifies the
> principle and links the detail.

## 1. Stack canon

1. **Implementation language: OPEN decision.** No language, framework, test runner, formatter or
   linter is chosen. They are decided by a MINOR amendment (principle 33, logged in
   `governance/decisions.md`) before the first code task; no code merges before that.
2. Supported platforms are **macOS and Linux**. Every feature works and is tested on both
   (CI runs on both). Windows is out of scope; adding it is a MINOR amendment.
3. **Dependencies are reproducible.** The project uses the dependency pinning and verification
   mechanisms of the chosen stack; its dependency lockfiles, or their equivalent, are committed.
   Dependency lockfiles are distinct from the source integrity lockfile (principle 25).

## 2. Quality bar

4. TDD: every behaviour change starts with a failing test (red → green → refactor).
5. Line coverage **≥ 90 % on changed code**, measured in CI; below it the merge is blocked.
6. Tests never touch the real `$HOME`, keychain, SSH agent, cloud accounts, USB drives or any
   other real personal resource: filesystem behaviour runs in temporary directories, remote
   sources and the USB drive are faked. Fixtures contain only fake keys.
7. **Security testing.** Security-critical components (principles 9-16 and 21-28) have
   integration, regression and adversarial tests. Coverage thresholds alone are not evidence of
   security correctness. Tests cover the relevant failure scenarios, including: partial failures,
   invalid manifests, integrity mismatches, duplicate destinations, unsafe paths, path traversal,
   symlink substitution, concurrent execution, TOCTOU, backup failures, recovery failures,
   incorrect file permissions, secret leakage, unapproved source integrity lockfile changes, and
   attempts to bypass mandatory security controls.
8. Formatter and linter pass with zero warnings (tools fixed with principle 1).

## 3. Apply safety

9. **Preflight completes before any destination is modified.** Full manifest validation and the
   security preflight finish before the first persistent change; an invalid manifest or a failed
   preflight produces no persistent change (temporary resources may be used and are removed).
   Preflight covers, where applicable: manifest validity, destination conflicts, path
   confinement, source availability, integrity of the required content, security preconditions,
   and availability of the backup and recovery mechanisms needed.
10. **`--dry-run` makes no persistent change, local or remote.** It may use temporary resources,
    removed on exit. It creates no persistent backups, does not modify the source integrity
    lockfile, exposes no secrets, executes no source content and skips no security check. The
    plan it shows matches the operations apply would perform with the same inputs and the same
    observed state. It does not guarantee a later run: if the state changes, apply detects the
    unmet preconditions and acts safely (principle 16).
11. **No destructive operation without a recoverable copy.** Before an existing destination is
    overwritten, relinked or removed, a recoverable backup is made that preserves what safe
    recovery needs, including the relevant metadata (e.g. file type, link target, permissions).
    If creating or verifying the backup fails, that destination is not modified.
12. **Atomic writes, per file.** Each file is written to a temporary file and moved into place
    atomically; a failure leaves the previous file intact. Temporary files are created in the
    destination directory, with the final permissions or stricter from the first byte, protected
    against substitution and race conditions, and removed when no longer needed. Atomicity is per
    file only: an apply that modifies several destinations is not atomic as a whole, and its
    partial failures are handled by recovery (principle 15).
13. **Apply is idempotent.** A second run with the same inputs, the same verified contents and an
    unaltered destination state reports zero changes.
14. **Destinations are confined.** Destinations must resolve inside the user's home directory;
    paths that escape through `..` or symlinks fail validation. Two sources providing the same
    destination fail validation, detected before any destination is modified; there is no source
    priority, precedence, automatic override, automatic conflict resolution or merge between
    sources. dotctl never executes content from a source and refuses to run as root. These
    checks are enforced again at the point of mutation (principle 16).
15. **Recovery and rollback.** Every apply operation is recoverable. Partial failures are reported
    explicitly and support deterministic rollback or recovery; a failed operation is never
    reported as successful. Recovery keeps the same guarantees as apply, including destination
    confinement, permissions, secret protection and integrity, and never silently overwrites
    unrelated changes made after the original operation.
16. **Concurrency and filesystem safety.** Concurrent operations affecting the same destinations
    are prevented. Destination identity, confinement and the relevant preconditions are
    revalidated and enforced at the point of mutation, with mechanisms resistant to race
    conditions and symlink substitution. Unexpected changes make the operation fail safely. These
    guarantees also apply to backup, rollback and recovery.

## 4. Branching & shipping

17. Work happens on a branch off `master`; merge via PR. `master` is closed to direct work.
18. Commit messages are gitmoji + Conventional Commits (`✨ feat(scope): subject`).
    Enforced by the rsc `gitmoji-guard` hook.
19. **Every commit and release tag is signed and verified against an authorized identity.**
    Commits authored locally are signed with the maintainer's key; merge commits created by the
    hosting platform are accepted when signed by the platform; release tags are signed by an
    authorized identity. Signature verification is a condition for accepting a change; unsigned
    or unverified commits are rejected by branch protection. Nobody bypasses signing controls;
    agents never use `--no-gpg-sign` and never have direct access to private signing keys. The
    authorized identities are listed in `governance/authorized-signers.md`.
20. **Git authorship is the human's.** No `Co-Authored-By` an AI, no "generated with" footer, no
    attribution to AI tools. Enforced at the `ship` phase. This does not prevent keeping internal
    records of agent actions for audit and governance.

## 5. Security & privacy floor

Detail and rationale: [[decisions/security-rules]].

21. **The USB drive is the only source of protected files;** they are never committed to any
    repository or stored in the wiki or RSC Brain. The manifest holds only their destination,
    permissions and SHA-256. Backups of protected files live in a single `0700` directory, are
    listed by a command, have a retention limit and are deleted only in a controlled way.
22. The USB drive is identified by label or UUID. **Every required protected file is verified
    against its SHA-256 before any destination is modified;** a mismatch writes nothing and fails
    the run. The content written is the content that was verified: nothing can be substituted
    between verification and write.
23. Protected files, their temporary files and their backups are created with restrictive
    permissions (e.g. `0600`) from the first byte, never written first and `chmod`-ed after.
    Backups keep the same or stricter permissions.
24. **Remote sources are untrusted until verified.** Git sources resolve to immutable commit
    identifiers; signed refs are verified against explicitly authorized identities; the content
    used is the content of the verified commit. Files from S3 and Dropbox are verified by SHA-256
    against the approved source integrity lockfile (principle 25). An integrity mismatch blocks
    the affected content. TLS verification is never disabled. No remote content is trusted
    automatically.
25. **Source integrity lockfile.** The SHA-256 of every file used from S3 and Dropbox is recorded
    in a source integrity lockfile that:
    - is version-controlled in Git, and its changes are accepted only after human review and
      approval (principle 28);
    - is generated or updated only by a dedicated dotctl command, which produces a reviewable
      proposal, never an approval; generating a hash does not approve the content;
    - is never updated automatically by apply or dry run, and never accepts new hashes
      automatically after an integrity error;
    - contains no credentials and no protected-file content;
    - makes unexpected changes in remote content detectable and blocks content whose hash does
      not match the approved value.
    Its name, format, schema and location are decided in the specification phase.
26. **Source credentials** (those dotctl uses to read sources) come only from the environment, the
    system keychain, the SSH agent, or the provider's standard credential chain; never from the
    manifest or command-line arguments. dotctl never persists the credentials it uses to read
    sources. Deploying a protected file that contains a credential is governed by principles
    21-23.
27. **No secret is exposed, in full or in part,** in logs, standard output, standard error, dry
    run, diffs, errors, reports, test evidence, CI/CD artifacts, documentation or RSC Brain. This
    covers protected-file content and source credentials. The SHA-256 of a protected file recorded
    in the manifest is not secret content.
28. **Always-human areas.** Changes in these areas never merge without a person's review and
    approval (see `REVIEW.md`): the USB source and protected files; integrity verification and
    hash-verification mechanisms; credential loading and handling; destination writes; backups;
    rollback and recovery; concurrency and TOCTOU protection; CI/CD and releases; signature
    verification and the list of authorized signing identities; the source integrity lockfile, the
    mechanism that generates or updates it, the approval of new hashes and the controls that
    approve new versions of it; security controls; the constitution; governance policies; agent
    authorizations and execution policies; and any mechanism that enforces one of these controls,
    which gets the same review level as the control it protects. No agent approves hashes it
    generated or bypasses human review.

## 6. Governance & knowledge

29. **Constitutional authority.** The constitution is the highest-order normative document of the
    project. No specification, task, ADR, agent instruction, skill, hook or execution policy may
    override it. Its authoritative copy is `governance/constitution.md` in Git. RSC Brain provides
    contextual knowledge and does not supersede or modify version-controlled normative documents.
    A detected constitutional conflict blocks the affected operation until it is resolved.
30. **The wiki mirror matches Git.** `02-DOCS/wiki/sdd/constitution.md` mirrors
    `governance/constitution.md` for the tools that read that path. Its header records the source
    commit and the SHA-256 of the Git file; without that header it is byte-identical to the Git
    file at that commit. It is updated only after the change is merged into `master`, never
    before. If the mirror does not match Git, Git prevails and work stops until the mirror is
    corrected.
31. **Agent governance.** Agents operate only within explicitly authorized execution policies.
    Agents never bypass security controls; grant themselves additional permissions; modify their
    own authorization boundaries to evade controls; access real secrets without explicit
    authorization; approve their own changes in always-human areas; approve source integrity
    hashes they generated; push, merge or release without explicit human approval; or ratify
    constitutional amendments or other decisions reserved for humans. Human review and execution
    authorization are distinct requirements; one does not imply the other. The absence of an
    explicit prohibition is not an authorization.
32. **Decisions are recorded and traceable.** Every significant decision is appended to
    `governance/decisions.md` (date, options, why), which changes only through a pull request, and
    is journalled in the `dotctl` RSC Brain. A decision has normative effect only when it is
    recorded in `governance/decisions.md`. `02-DOCS/wiki/sdd/decisions.md` is the working journal
    of the rsc skills and has no normative authority. Version-controlled normative documents are
    the source of authority; RSC Brain is memory and context and cannot replace or modify a
    normative decision. Decision records keep their history: a revoked or superseded decision is
    marked by a new entry, never by rewriting the old one.

## 7. Amendments

33. **The constitution changes only by ratified amendment.** Versions are semantic:
    - **MAJOR** — incompatible changes, removing or weakening a guarantee, or changing a trust
      boundary;
    - **MINOR** — new principles, additional guarantees or compatible extensions;
    - **PATCH** — editorial corrections with no normative effect.

    Every amendment states: an identifier or reference; the justification; the impact analysis;
    the principles, controls and documents affected; migration requirements where applicable;
    the explicit human ratification; and its entry in the Amendment log. Agents may propose
    amendments but never ratify them. Changes made before the first ratification keep the version
    `v1.0.0 (proposed)`.

## Definition of Done (the merge bar `verify` runs against)

A change ships only when every applicable item holds. **Control:** A = automatic check ·
E = documentary evidence · R = human review · H = explicit human authorization.
**Enforcement** is the state of the control itself, not of the rule: *Pending* = pending
implementation (the item is checked by hand with evidence until then, and never reported as
automatically verified) · *Documented* = defined in writing only · *Implemented* = a mechanism exists.

| # | Criterion | Principles | Control | Enforcement |
|---|-----------|-----------|---------|-------------|
| D1 | Stack selected by ratified amendment before any implementation | 1 | H | Pending human approval |
| D2 | Works and is tested on macOS and Linux | 2 | A | Pending |
| D3 | Dependencies reproducible; lockfiles committed | 3 | A | Pending |
| D4 | TDD: a failing test precedes each behaviour change | 4 | E, R | Documented |
| D5 | Line coverage ≥ 90 % on changed code | 5 | A | Pending |
| D6 | No real personal resources in tests | 6 | A, R | Pending |
| D7 | Security-critical integration, regression and adversarial tests | 7 | A, R | Pending |
| D8 | Formatter and linter clean | 8 | A | Pending |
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
| D22 | Remote sources: immutable commits, authorized signed refs, TLS on | 24 | A | Pending |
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

## Amendment log (append-only)

| Date | Version | Change | Why |
|------|---------|--------|-----|
| 2026-12-24 | draft | Draft generated by `rsc onboard`. | The SDD floor needs a constitution; ratification is the `constitution` phase's. |
| 2026-12-24 | v1.0.0 (proposed) | Language-independent principles drafted; language left open. | User decisions: macOS + Linux, TDD + 90 %, four always-human areas, stack deferred. |
| 2026-12-24 | v1.0.0 (proposed) | Pre-ratification amendments: signed commits (16), credential sources widened and never on disk (22), dry run may fetch to a temp dir (9), USB-only + backup directory for protected files (18), temp files in destination dir (11), remote sources verified (21), destinations confined / no exec / no root (13). Renumbered. | Requested by the user before ratification. |
| 2026-12-24 | v1.0.0 (proposed) | Wording: 16 accepts platform-signed merge commits and enforces via branch protection; 22 says "never persists" source credentials and defers protected files that contain credentials to 18-20. | Requested by the user: resolves the merge-signing gap and the overlap between 22 and protected files. |
| 2026-12-24 | v1.0.0 (proposed) | Constitutional review before ratification. Authoritative copy moved to `governance/constitution.md` in Git, wiki copy becomes a mirror (new 30). Rewritten: 3 (dependency reproducibility), 9 (preflight), 10 (dry run), 11 (recoverable backups), 12 (per-file atomicity), 13 (idempotency conditions), 14 (no source precedence), 19 (signatures, tags, authorized identities), 20 (internal traceability), 21-23 (protected files), 24-25 (remote sources and source integrity lockfile), 26-28 (credentials, leakage, always-human areas), 32 (decisions in `governance/decisions.md`). New: 7 (security testing), 15 (recovery and rollback), 16 (concurrency and filesystem safety), 29 (constitutional authority), 31 (agent governance), 33 (amendments). Renumbered 1-33; correspondence with the previous numbering in `governance/decisions.md` (DR-008). Definition of Done rewritten with control types and enforcement state. | Requested by the user before the first ratification; binding decisions DR-002 to DR-007 in `governance/decisions.md`. Version unchanged. |
| 2026-12-24 | v1.0.0 (proposed) | Review adjustments: 19 and 28 point to `governance/authorized-signers.md` (an always-human area); 30 no longer covers a mirror of decisions; 32 gives normative effect only to `governance/decisions.md`, changed only through a pull request, and states that `02-DOCS/wiki/sdd/decisions.md` has no authority. | Requested by the user at Checkpoint B (DR-009, DR-011). Version unchanged. |
| 2026-12-24 | v1.0.0 | **Ratified.** The maintainer (Coren) ratified constitution v1.0.0 explicitly on 2026-12-24 ("Ratifico la constitución v1.0.0."). Status set to ratified; "(proposed)" removed. Definition of Done enforcement updated: D17 and D19 (commit signing) implemented by classic branch protection on `master`, applied and verified by the maintainer with the coren-d account on 2026-12-24 19:27 CET (pull request required, 0 approving reviews; signed commits required; enforced for admins; no force pushes or deletions; merge commit and squash allowed, rebase disabled); release tag signing still pending. Principles 28 and 32 re-wrapped, text unchanged. | Explicit human ratification (principle 33). |
