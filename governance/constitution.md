---
type: constitution
title: dotctl — Constitution
description: The non-negotiable principles every rsc-sdd phase obeys.
tags: [sdd, constitution]
timestamp: 2026-12-25T11:00:00Z
topic: sdd
status: proposed
version: v1.1.0 (proposed)
---

# dotctl — Constitution

> Version: v1.1.0 (proposed) · Ratified: 2026-12-24 · Last amended: 2026-12-25
> AMD-v1.1.0 is pending ratification; until it is ratified, v1.0.1 remains in force.
> The non-negotiable principles every rsc-sdd phase obeys. The authoritative copy is
> `governance/constitution.md` in Git; `02-DOCS/wiki/sdd/constitution.md` is a mirror (principle 30).
> Stack mechanics will live in `02-DOCS/wiki/stack/*` once a stack exists; this file ratifies the
> principle and links the detail.

## 1. Stack canon

1. **Implementation language: Go, release branch 1.27.** Only Go releases supported upstream are
   used. The exact toolchain version is pinned in the repository, and CI fails when the toolchain
   in use differs from the pin. Moving to another Go branch is a MINOR amendment, made before the
   branch in use loses upstream support. The tools are: `go test` (test runner), `gofmt`
   (formatter), `golangci-lint` (linter), `gocover-cobertura` with `diff-cover` (coverage of
   changed code, principle 5) and go-git v5, its stable line (Git access, principle 24). Each tool
   and library is pinned to an exact version in the repository (principle 3). Decided by
   AMD-v1.1.0 (`governance/decisions.md`, DR-014 to DR-018).
2. Supported platforms are **macOS and Linux**. Every feature works and is tested on both
   (CI runs on both). Windows is out of scope; adding it is a MINOR amendment.
3. **Dependencies are reproducible.** The project uses the dependency pinning and verification
   mechanisms of the chosen stack; its dependency lockfiles, or their equivalent, are committed.
   Dependency lockfiles are distinct from the source integrity lockfile (principle 25).

## 2. Quality bar

4. TDD: every behaviour change starts with a failing test (red → green → refactor).
5. Line coverage **≥ 90 % on changed code**, measured in CI; below it the merge is blocked. The
   Go coverage profile is converted to Cobertura and `diff-cover` checks the lines changed against
   the target branch (tools fixed with principle 1).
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
24. **Remote sources are untrusted until verified.** A Git source is used at one of:
    - a commit pinned in the manifest by its full identifier, verified by matching that
      identifier; no signature is required; or
    - once supported (not in v1), a signed ref verified against explicitly authorized identities.

    The content used is the content of the commit so verified. dotctl never changes a pinned
    commit: not in apply, not in dry run and not after an error. In v1, Git sources are SHA-1
    repositories reached over HTTPS or SSH; `file://` sources are not supported, and a SHA-256
    repository is rejected during preflight (principle 9). Files from S3 and Dropbox are verified
    by SHA-256 against the approved source integrity lockfile (principle 25). An integrity
    mismatch blocks the affected content. TLS verification is never disabled. No remote content
    is trusted automatically.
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
    the explicit human ratification; and its entry in the Amendment log
    (`governance/amendment-log.md`). Agents may propose amendments but never ratify them. Changes
    made before the first ratification keep the version `v1.0.0 (proposed)`.

## Definition of Done and Amendment log

The Definition of Done (the merge bar `verify` runs against) is in
`governance/definition-of-done.md`; the append-only Amendment log is in
`governance/amendment-log.md`. Both are part of this constitution: they change only by ratified
amendment (principle 33), fall under the always-human areas (principle 28) and are not mirrored
to the wiki (principle 30 covers this file only).
