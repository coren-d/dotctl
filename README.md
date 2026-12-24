# dotctl

Deploy system configuration (dotfiles) from several sources at once: GitHub, GitLab, AWS S3, Dropbox, and protected files kept on a USB drive.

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

## Manifest (draft)

```yaml
sources:
  base:    { type: git, url: git@github.com:OWNER/dotfiles.git, ref: main }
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
- Source credentials (AWS, Dropbox, git) are read from the environment or the system keychain, never from the manifest.

## Roadmap

1. Parse and validate the manifest.
2. Apply from a local folder, with dry run and backups.
3. Git source (GitHub and GitLab).
4. AWS S3 source.
5. Dropbox source.
6. USB source for protected files.
7. Combine several sources and resolve conflicts.

## Development

The implementation language has not been chosen yet. Build and usage instructions will be added with the first working command.

## License

To be decided.
