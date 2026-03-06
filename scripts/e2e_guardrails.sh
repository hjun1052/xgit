#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

BIN="$TMP_DIR/xgit"
CFG_HOME="$TMP_DIR/config"
REPO="$TMP_DIR/repo"

fail() {
  echo "guardrails e2e failed: $*" >&2
  exit 1
}

expect_fail() {
  local out_file="$1"
  shift
  set +e
  "$@" >"$out_file" 2>&1
  local ec=$?
  set -e
  if [ "$ec" -eq 0 ]; then
    echo "expected failure but command succeeded: $*" >&2
    cat "$out_file" >&2 || true
    exit 1
  fi
}

expect_contains() {
  local file="$1"
  local needle="$2"
  if ! grep -q "$needle" "$file"; then
    echo "expected output to contain: $needle" >&2
    cat "$file" >&2 || true
    exit 1
  fi
}

echo "[1/8] build xgit"
(
  cd "$ROOT_DIR"
  go build -o "$BIN" ./cmd/xgit
)

echo "[2/8] create test repo"
mkdir -p "$REPO"
cd "$REPO"

git init -b main >/dev/null
git config user.name "xgit-guard"
git config user.email "xgit-guard@example.com"

cat > go.mod <<'EOF'
module xgit-guard-demo

go 1.22
EOF

cat > calc.go <<'EOF'
package calc

func Add(a, b int) int {
	return a + b
}
EOF

cat > calc_test.go <<'EOF'
package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(1, 2) != 3 {
		t.Fatalf("expected 3")
	}
}
EOF

git add go.mod calc.go calc_test.go
git commit -m "init calc module" >/dev/null

echo "[3/8] init config + shell guard"
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" init --provider mock --non-interactive >/dev/null
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" config set allow-shell off

SHELL_BLOCK_LOG="$TMP_DIR/shell-block.log"
expect_fail "$SHELL_BLOCK_LOG" env XDG_CONFIG_HOME="$CFG_HOME" "$BIN" test-fix --provider mock --test "go test ./... && echo done"
expect_contains "$SHELL_BLOCK_LOG" "shell execution required"

echo "[4/8] allow shell + run test-fix"
cat > calc.go <<'EOF'
package calc

func Add(a, b int) int {
	return a + b + 1
}
EOF

XDG_CONFIG_HOME="$CFG_HOME" "$BIN" config set allow-shell on
TEST_FIX_LOG="$TMP_DIR/test-fix.log"
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" test-fix --provider mock --test "go test ./... && echo done" --auto-apply >"$TEST_FIX_LOG" 2>&1
expect_contains "$TEST_FIX_LOG" "test-fix applied and tests are now passing"
go test ./... >/dev/null
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" config set allow-shell off

echo "[5/8] merge out-of-scope guardrail"
cat > conflict.txt <<'EOF'
base
EOF
git add conflict.txt
git commit -m "add merge conflict seed" >/dev/null

git checkout -b merge-right >/dev/null
cat > conflict.txt <<'EOF'
right
EOF
git add conflict.txt
git commit -m "right side" >/dev/null

git checkout main >/dev/null
cat > conflict.txt <<'EOF'
left
EOF
git add conflict.txt
git commit -m "left side" >/dev/null

set +e
git merge merge-right >/dev/null 2>&1
merge_ec=$?
set -e
if [ "$merge_ec" -eq 0 ]; then
  fail "expected merge conflict for guardrail test"
fi

MERGE_GUARD_LOG="$TMP_DIR/merge-guard.log"
expect_fail "$MERGE_GUARD_LOG" env XDG_CONFIG_HOME="$CFG_HOME" XGIT_MOCK_MERGE_MODE=out-of-scope "$BIN" merge --provider mock --auto-apply
expect_contains "$MERGE_GUARD_LOG" "out-of-scope"
git merge --abort >/dev/null

echo "[6/8] rebase fail path + abort"
cat > rebase.txt <<'EOF'
base
EOF
git add rebase.txt
git commit -m "rebase base" >/dev/null

git checkout -b topic >/dev/null
cat > rebase.txt <<'EOF'
topic
EOF
git add rebase.txt
git commit -m "topic change" >/dev/null

git checkout main >/dev/null
cat > rebase.txt <<'EOF'
main
EOF
git add rebase.txt
git commit -m "main change" >/dev/null

git checkout topic >/dev/null
REBASE_FAIL_LOG="$TMP_DIR/rebase-fail.log"
expect_fail "$REBASE_FAIL_LOG" env XDG_CONFIG_HOME="$CFG_HOME" XGIT_MOCK_MERGE_MODE=out-of-scope "$BIN" rebase main --provider mock --auto-resolve --auto-apply
expect_contains "$REBASE_FAIL_LOG" "out-of-scope"

REBASE_ABORT_LOG="$TMP_DIR/rebase-abort.log"
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" rebase --abort >"$REBASE_ABORT_LOG" 2>&1
expect_contains "$REBASE_ABORT_LOG" "Rebase aborted"

echo "[7/8] rebase success path + auto pipeline"
REBASE_OK_LOG="$TMP_DIR/rebase-ok.log"
env XDG_CONFIG_HOME="$CFG_HOME" XGIT_MOCK_MERGE_MODE=ours "$BIN" rebase main --provider mock --auto-resolve --auto-apply >"$REBASE_OK_LOG" 2>&1
expect_contains "$REBASE_OK_LOG" "Rebase completed successfully"

cat > calc.go <<'EOF'
package calc

func Add(a, b int) int {
	return a + b + 1
}
EOF

AUTO_LOG="$TMP_DIR/auto.log"
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" auto --provider mock --test "go test ./..." --aggressive >"$AUTO_LOG" 2>&1
expect_contains "$AUTO_LOG" "Auto detected failing tests. Running xgit test-fix."
expect_contains "$AUTO_LOG" "test-fix applied and tests are now passing"
go test ./... >/dev/null

echo "[8/8] done"
echo "Guardrails e2e passed"
