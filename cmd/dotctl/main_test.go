package main

import (
	"io"
	"os"
	"testing"
)

// runMain runs main in-process with os.Args, os.Stdout, os.Stderr and the
// exit function replaced, so it needs no real terminal. It returns the exit
// code and what main wrote to stdout and stderr.
func runMain(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	outFile, errFile := tempFile(t), tempFile(t)

	savedArgs, savedStdout, savedStderr, savedExit := os.Args, os.Stdout, os.Stderr, exit
	t.Cleanup(func() {
		os.Args, os.Stdout, os.Stderr, exit = savedArgs, savedStdout, savedStderr, savedExit
	})

	code = -1
	os.Args = append([]string{"dotctl"}, args...)
	os.Stdout, os.Stderr = outFile, errFile
	exit = func(c int) { code = c }

	main()

	return code, readAll(t, outFile), readAll(t, errFile)
}

// tempFile creates an empty file under t.TempDir(), closed when the test ends.
func tempFile(t *testing.T) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

// readAll returns everything written to f.
func readAll(t *testing.T, f *os.File) string {
	t.Helper()
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestMainWritesResultToStdout(t *testing.T) {
	code, stdout, stderr := runMain(t, "version")

	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if want := "dotctl dev\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
}

func TestMainWritesErrorsToStderr(t *testing.T) {
	code, stdout, stderr := runMain(t, "bogus")

	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if want := "dotctl: unknown command \"bogus\"\nRun 'dotctl help' to list the commands.\n"; stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
}
