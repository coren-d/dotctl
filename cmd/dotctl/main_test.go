package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMainWiresArgsStdoutAndExitCode runs main in-process with os.Args,
// os.Stdout and the exit function replaced, so it needs no real terminal.
func TestMainWiresArgsStdoutAndExitCode(t *testing.T) {
	out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = out.Close() })

	savedArgs, savedStdout, savedExit := os.Args, os.Stdout, exit
	t.Cleanup(func() { os.Args, os.Stdout, exit = savedArgs, savedStdout, savedExit })

	code := -1
	os.Args = []string{"dotctl", "version"}
	os.Stdout = out
	exit = func(c int) { code = c }

	main()

	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	got, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	if want := "dotctl dev\n"; string(got) != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}
