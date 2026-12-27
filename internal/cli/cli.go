// Package cli parses the dotctl command line and dispatches commands.
package cli

import (
	"fmt"
	"io"
)

// Version is the dotctl version. Release builds set it with
// -ldflags "-X github.com/coren-d/dotctl/internal/cli.Version=<version>".
var Version = "dev"

// help follows the version line printed by printHelp.
const help = `
Deploy dotfiles and system configuration into your home directory from several
sources (Git, AWS S3, Dropbox), with protected files loaded from a USB drive.

Usage:
  dotctl <command>

Commands:
  help      Show this help
  version   Print the dotctl version
`

// Exit codes returned by Run.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

// Run executes the command named in args (without the program name) and
// returns the process exit code. With no command it prints the help. Write
// errors on stderr are ignored: there is nowhere left to report them.
func Run(args []string, stdout, stderr io.Writer) int {
	command := "help"
	if len(args) > 0 {
		command = args[0]
	}

	switch command {
	case "help", "-h", "--help":
		if len(args) > 1 {
			return usageError(stderr, "help takes no arguments")
		}
		return write(stdout, stderr, "help", "dotctl %s\n%s", Version, help)
	case "version":
		if len(args) > 1 {
			return usageError(stderr, "version takes no arguments")
		}
		return write(stdout, stderr, "version", "dotctl %s\n", Version)
	default:
		return usageError(stderr, fmt.Sprintf("unknown command %q", command))
	}
}

// write prints to stdout and turns a write failure into an error exit code.
func write(stdout, stderr io.Writer, what, format string, a ...any) int {
	if _, err := fmt.Fprintf(stdout, format, a...); err != nil {
		_, _ = fmt.Fprintf(stderr, "dotctl: writing %s: %v\n", what, err)
		return exitError
	}
	return exitOK
}

// usageError reports a command-line mistake and points to the help.
func usageError(stderr io.Writer, msg string) int {
	_, _ = fmt.Fprintf(stderr, "dotctl: %s\nRun 'dotctl help' to list the commands.\n", msg)
	return exitUsage
}
