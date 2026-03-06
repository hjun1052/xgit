package workflow

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	cfgpkg "github.com/hjun1052/xgit/internal/config"
)

func TestParseAliasStep(t *testing.T) {
	tests := []struct {
		in      string
		want    []string
		wantErr bool
	}{
		{in: `review --base main`, want: []string{"review", "--base", "main"}},
		{in: `commit -m "feat: add thing"`, want: []string{"commit", "-m", "feat: add thing"}},
		{in: `test-fix --test 'go test ./...'`, want: []string{"test-fix", "--test", "go test ./..."}},
		{in: ``, want: nil},
		{in: `commit "unterminated`, wantErr: true},
	}

	for _, tc := range tests {
		got, err := parseAliasStep(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("expected error for input %q", tc.in)
			}
			continue
		}
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", tc.in, err)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("parseAliasStep(%q)=%v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestRunAliasSuccessAndFailure(t *testing.T) {
	cfg := cfgpkg.Default()
	cfg.Aliases = map[string][]string{
		"ship": {"review --base main", "commit --apply"},
		"bad":  {"review --base main", "fail"},
		"oops": {`commit "unterminated`},
	}

	logFile := filepath.Join(t.TempDir(), "alias-helper.log")
	t.Setenv("GO_WANT_ALIAS_HELPER_PROCESS", "1")
	t.Setenv("XGIT_ALIAS_TEST_LOG", logFile)

	restore := patchAliasProcessHooksForTest(t)
	defer restore()

	if err := RunAlias(cfg, "ship", []string{"--signoff"}); err != nil {
		t.Fatalf("RunAlias(ship): %v", err)
	}

	data, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("read helper log: %v", err)
	}
	lines := splitNonEmptyLinesForTest(string(data))
	if len(lines) < 2 {
		t.Fatalf("expected at least 2 helper log lines, got %v", lines)
	}
	if !strings.Contains(lines[0], "ship|review --base main") {
		t.Fatalf("unexpected first alias step log: %q", lines[0])
	}
	if !strings.Contains(lines[1], "ship|commit --apply --signoff") {
		t.Fatalf("unexpected second alias step log: %q", lines[1])
	}

	if err := RunAlias(cfg, "bad", nil); err == nil || !strings.Contains(err.Error(), "failed at step 2") {
		t.Fatalf("expected step failure error, got %v", err)
	}

	if err := RunAlias(cfg, "oops", nil); err == nil || !strings.Contains(err.Error(), "parse failed") {
		t.Fatalf("expected parse error, got %v", err)
	}
}

func TestAliasHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_ALIAS_HELPER_PROCESS") != "1" {
		return
	}

	args := os.Args
	sep := -1
	for i, a := range args {
		if a == "--" {
			sep = i
			break
		}
	}
	if sep >= 0 {
		args = args[sep+1:]
	} else {
		args = nil
	}

	logPath := os.Getenv("XGIT_ALIAS_TEST_LOG")
	stack := os.Getenv("XGIT_ALIAS_STACK")
	line := fmt.Sprintf("%s|%s\n", stack, strings.Join(args, " "))
	if logPath != "" {
		_ = os.WriteFile(logPath, append(readFileBytesForTest(logPath), []byte(line)...), 0o644)
	}

	if len(args) > 0 && args[0] == "fail" {
		os.Exit(7)
	}
	os.Exit(0)
}

func patchAliasProcessHooksForTest(t *testing.T) func() {
	t.Helper()
	prevResolver := resolveAliasExecutable
	prevSpawner := spawnAliasCommand

	resolveAliasExecutable = func() (string, error) {
		return "xgit-test-helper", nil
	}
	spawnAliasCommand = func(_ string, args ...string) *exec.Cmd {
		cmdArgs := append([]string{"-test.run=TestAliasHelperProcess", "--"}, args...)
		return exec.Command(os.Args[0], cmdArgs...)
	}
	return func() {
		resolveAliasExecutable = prevResolver
		spawnAliasCommand = prevSpawner
	}
}

func splitNonEmptyLinesForTest(s string) []string {
	out := []string{}
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func readFileBytesForTest(path string) []byte {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return b
}
