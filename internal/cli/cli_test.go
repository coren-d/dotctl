package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// helpDev is the full help text for a build whose Version is "dev".
const helpDev = `dotctl dev

Deploy dotfiles and system configuration into your home directory from several
sources (Git, AWS S3, Dropbox), with protected files loaded from a USB drive.

Usage:
  dotctl <command>

Commands:
  help      Show this help
  version   Print the dotctl version
`

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		version    string
		wantCode   int
		wantStdout string
		wantStderr string // substring; empty means stderr must be empty
	}{
		{
			name:       "version prints the default build version",
			args:       []string{"version"},
			version:    "dev",
			wantCode:   0,
			wantStdout: "dotctl dev\n",
		},
		{
			name:       "version prints the version set at build time",
			args:       []string{"version"},
			version:    "v1.2.3",
			wantCode:   0,
			wantStdout: "dotctl v1.2.3\n",
		},
		{
			name:       "no command prints help and succeeds",
			args:       nil,
			version:    "dev",
			wantCode:   0,
			wantStdout: helpDev,
		},
		{
			name:       "help prints help",
			args:       []string{"help"},
			version:    "dev",
			wantCode:   0,
			wantStdout: helpDev,
		},
		{
			name:       "-h prints help",
			args:       []string{"-h"},
			version:    "dev",
			wantCode:   0,
			wantStdout: helpDev,
		},
		{
			name:       "--help prints help",
			args:       []string{"--help"},
			version:    "dev",
			wantCode:   0,
			wantStdout: helpDev,
		},
		{
			name:       "help shows the version set at build time",
			args:       []string{"help"},
			version:    "v1.2.3",
			wantCode:   0,
			wantStdout: strings.Replace(helpDev, "dotctl dev\n", "dotctl v1.2.3\n", 1),
		},
		{
			name:       "unknown command is rejected with a hint",
			args:       []string{"apply"},
			version:    "dev",
			wantCode:   2,
			wantStderr: "dotctl: unknown command \"apply\"\nRun 'dotctl help' to list the commands.\n",
		},
		{
			name:       "version takes no arguments",
			args:       []string{"version", "extra"},
			version:    "dev",
			wantCode:   2,
			wantStderr: "dotctl: version takes no arguments",
		},
		{
			name:       "help takes no arguments",
			args:       []string{"help", "extra"},
			version:    "dev",
			wantCode:   2,
			wantStderr: "dotctl: help takes no arguments",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			saved := Version
			Version = tt.version
			t.Cleanup(func() { Version = saved })

			var stdout, stderr bytes.Buffer
			code := Run(tt.args, &stdout, &stderr)

			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if got := stdout.String(); got != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", got, tt.wantStdout)
			}
			got := stderr.String()
			if tt.wantStderr == "" && got != "" {
				t.Errorf("stderr = %q, want empty", got)
			}
			if !strings.Contains(got, tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", got, tt.wantStderr)
			}
		})
	}
}

// failingWriter fails every write, like stdout redirected to a full disk.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("no space left on device") }

func TestRunReportsStdoutWriteFailure(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantStderr string
	}{
		{
			name:       "version",
			args:       []string{"version"},
			wantStderr: "dotctl: writing version: no space left on device",
		},
		{
			name:       "help",
			args:       nil,
			wantStderr: "dotctl: writing help: no space left on device",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stderr bytes.Buffer
			code := Run(tt.args, failingWriter{}, &stderr)

			if code != 1 {
				t.Errorf("exit code = %d, want 1", code)
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}
