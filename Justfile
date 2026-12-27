# Tasks for working on dotctl. Run `just` to list them.
# `just check` runs the same gates as CI (.github/workflows/ci.yml); keep both in step.

set shell := ["bash", "-euo", "pipefail", "-c"]
set positional-arguments

# Local tools (golangci-lint, diff-cover) live here, outside Git.
tools := justfile_directory() / ".tools"
golangci_lint := tools / "bin" / "golangci-lint"
diff_cover := tools / "venv" / "bin" / "diff-cover"

# Version stamped into the binary: the Git description, or "dev" outside a Git checkout.
# Passed to the shell as an environment variable, never pasted into the command line,
# so a tag name such as `v1$(cmd)` is not run by the shell.
export DOTCTL_VERSION := `git describe --tags --always --dirty 2>/dev/null || echo dev`

# List the tasks
default:
    @just --list

# Install the pinned, hash-verified tools and download Go modules
setup:
    go mod download
    go mod verify
    ci/install-golangci-lint.sh "{{ tools }}/bin"
    python3 -c 'import sys; sys.exit(sys.version_info < (3, 11))' \
      || { echo "diff-cover needs Python 3.11 or newer" >&2; exit 1; }
    python3 -m venv "{{ tools }}/venv"
    "{{ tools }}/venv/bin/pip" install --quiet --require-hashes --only-binary :all: \
      -r ci/requirements-diff-cover.txt

# Build a static binary into bin/dotctl
build:
    CGO_ENABLED=0 go build -trimpath \
      -ldflags "-X github.com/coren-d/dotctl/internal/cli.Version=$DOTCTL_VERSION" \
      -o bin/dotctl ./cmd/dotctl

# Build and run dotctl with the given arguments, e.g. `just run version`.
# Runs the binary instead of `go run`, which turns every failure into exit code 1.
run *args: build
    ./bin/dotctl "$@"

# Run the tests with the race detector; extra arguments go to `go test`
test *args:
    go test -race "$@" ./...

# Coverage of changed code against BASE, at least 90 % (principle 5)
cover base="origin/master":
    git rev-parse --verify --quiet "$1^{commit}" > /dev/null \
      || { echo "No commit to compare coverage against: '$1'" >&2; exit 1; }
    go test -race -covermode=atomic -coverprofile=coverage.out ./...
    go tool gocover-cobertura < coverage.out > coverage.xml
    "{{ diff_cover }}" coverage.xml --compare-branch="$1" --include-untracked --fail-under=90

# Format the code with gofmt
fmt:
    gofmt -w .

# Fail if any file is not gofmt-formatted
fmt-check:
    #!/usr/bin/env bash
    set -euo pipefail
    unformatted="$(gofmt -l .)"
    if [ -n "$unformatted" ]; then
      echo "Files not formatted with gofmt:" >&2
      echo "$unformatted" >&2
      exit 1
    fi

# Run golangci-lint
lint:
    "{{ golangci_lint }}" run ./...

# Tidy go.mod and go.sum
tidy:
    go mod tidy

# Fail if the Go toolchain in use differs from the go.mod pin (principle 1)
toolchain-check:
    #!/usr/bin/env bash
    set -euo pipefail
    want="$(awk '$1 == "toolchain" { print $2 }' go.mod)"
    got="$(go env GOVERSION)"
    if [ -z "$want" ] || [ "$got" != "$want" ]; then
      echo "Go toolchain is '$got', go.mod pins '$want'" >&2
      exit 1
    fi
    echo "Go toolchain $got matches the pin"

# Verify modules and that go.mod and go.sum are tidy
mod-check:
    go mod verify
    go mod tidy -diff

# Run every CI gate locally
check: toolchain-check mod-check fmt-check lint cover

# Remove build and coverage output
clean:
    rm -rf bin coverage.out coverage.xml
