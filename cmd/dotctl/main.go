// Command dotctl deploys dotfiles and system configuration.
package main

import (
	"os"

	"github.com/coren-d/dotctl/internal/cli"
)

// exit is os.Exit, replaced in tests.
var exit = os.Exit

func main() {
	exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
