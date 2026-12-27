#!/usr/bin/env bash
# Installs the pinned golangci-lint release into the directory given as $1,
# after checking the archive against the SHA-256 recorded below
# (constitution, principles 1 and 3).
#
# The hashes come from golangci-lint-<version>-checksums.txt of the release.
# To move to another version, update VERSION and every hash in the same change.
set -euo pipefail

VERSION="2.16.0"

bindir="${1:?usage: install-golangci-lint.sh <bindir>}"

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$(uname -m)" in
  x86_64 | amd64) arch="amd64" ;;
  arm64 | aarch64) arch="arm64" ;;
  *) echo "unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac

case "${os}-${arch}" in
  linux-amd64) want="9bb2f6f4a1d527a30f4dbf185efcb6435e86578f3bef62eb0a476467ca15e758" ;;
  linux-arm64) want="528fd13315d32c624407cbd1f8e0193cbb469c3911ff5c998fbc5a40091e1066" ;;
  darwin-amd64) want="7710ab59de86192b35ec8426689c2f872a76ee4bd9bb32d1b5250a46bcdbe073" ;;
  darwin-arm64) want="8f3104e0d219eab74e020263cc3b7a19f5b8868bbf4778ccce2eaaa86bfe5bcf" ;;
  *) echo "unsupported platform: ${os}-${arch}" >&2; exit 1 ;;
esac

name="golangci-lint-${VERSION}-${os}-${arch}"
url="https://github.com/golangci/golangci-lint/releases/download/v${VERSION}/${name}.tar.gz"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

curl --proto '=https' --proto-redir '=https' --tlsv1.2 -sSfL -o "$tmp/archive.tar.gz" "$url"

if command -v sha256sum >/dev/null 2>&1; then
  got="$(sha256sum "$tmp/archive.tar.gz" | cut -d' ' -f1)"
else
  got="$(shasum -a 256 "$tmp/archive.tar.gz" | cut -d' ' -f1)"
fi
if [ "$got" != "$want" ]; then
  echo "golangci-lint archive SHA-256 mismatch: got $got, want $want" >&2
  exit 1
fi

tar -xzf "$tmp/archive.tar.gz" -C "$tmp" "${name}/golangci-lint"
mkdir -p "$bindir"
install -m 0755 "$tmp/${name}/golangci-lint" "$bindir/golangci-lint"
"$bindir/golangci-lint" version
