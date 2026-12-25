# dotctl

Deploy user configuration (dotfiles) into your home directory from several sources at once: GitHub, GitLab, AWS S3, Dropbox, and protected files kept on a USB drive.

> **Status: early development.** Nothing is implemented yet. This README describes the intended design and will change.

## Why

Most dotfile managers assume a single git repository. `dotctl` is meant for setups where configuration is split:

- public, shareable config in a git repository;
- work or machine-specific config in a private bucket or folder;
- secrets (SSH keys, tokens) that must never leave a physical device.

One manifest describes where each file comes from and where it goes.

## Planned features

- **Multiple sources in one run**: git (GitHub, GitLab), AWS S3, Dropbox, local folder, USB drive.
- **Declarative manifest**: every deployed file is listed with its source, destination, mode and permissions.
- **Link or copy** per file.
- **Dry run**: show what would change before touching anything.
- **Backups**: existing files are saved before being replaced.
- **Protected files from USB**: the drive is identified by label or UUID, and each file is checked against a SHA-256 hash before it is copied.
- **Verified remote content**: git sources are pinned to commits; files from S3 and Dropbox are checked against a version-controlled integrity lockfile whose changes a person reviews.

## Manifest (draft)

```yaml
sources:
  base:    { type: git, url: git@github.com:OWNER/dotfiles.git, ref: <commit> }
  work:    { type: s3, bucket: my-bucket, prefix: dotfiles/ }
  secrets: { type: usb, label: DOTKEYS }

files:
  - { from: base:zsh/.zshrc,        to: ~/.zshrc,          mode: link }
  - { from: work:aws/config,        to: ~/.aws/config,     mode: copy }
  - { from: secrets:ssh/id_ed25519, to: ~/.ssh/id_ed25519, mode: copy, perm: "0600", sha256: "<hash>" }
```

The format is not final.

## Security rules

- Protected files are never committed to this repository or to any dotfiles repository.
- The manifest stores only the destination, permissions and hash of a protected file, never its content.
- Source credentials (AWS, Dropbox, git) are read from the environment, the system keychain, the SSH agent or the provider's standard credential chain, never from the manifest.
- Files from S3 and Dropbox are verified against a version-controlled source integrity lockfile; changes to it require human review.
- dotctl only writes inside your home directory and refuses to run as root.

## Roadmap

1. Parse and validate the manifest.
2. Apply from a local folder, with dry run and backups.
3. Git source (GitHub and GitLab).
4. AWS S3 source.
5. Dropbox source.
6. USB source for protected files.
7. Combine multiple sources; two sources providing the same destination constitute a validation error.

## Development

The proposed implementation language is Go 1.27 (amendment AMD-v1.1.0, pending ratification). Build and usage instructions will be added with the first working command.

The project's rules are in [`governance/constitution.md`](governance/constitution.md) (with its [Definition of Done](governance/definition-of-done.md) and [amendment log](governance/amendment-log.md)) and its decisions in [`governance/decisions.md`](governance/decisions.md). How changes are reviewed: [`REVIEW.md`](REVIEW.md).

## License

To be decided.
