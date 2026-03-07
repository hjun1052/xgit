package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func TestMainVersionPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	oldArgs := os.Args
	os.Args = []string{"xgit", "version"}
	t.Cleanup(func() { os.Args = oldArgs })

	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("stdout pipe: %v", err)
	}
	os.Stdout = w
	t.Cleanup(func() { os.Stdout = oldStdout })

	done := make(chan string, 1)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		done <- buf.String()
	}()

	main()
	_ = w.Close()
	out := <-done
	_ = r.Close()

	if !strings.Contains(out, "xgit ") {
		t.Fatalf("expected version output, got %q", out)
	}
}
