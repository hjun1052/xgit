#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

BIN="$TMP_DIR/xgit"
CFG_HOME="$TMP_DIR/config"
REPO="$TMP_DIR/repo"

echo "[1/8] build xgit"
(
  cd "$ROOT_DIR"
  go build -o "$BIN" ./cmd/xgit
)

echo "[2/8] create test repo"
mkdir -p "$REPO"
cd "$REPO"

git init -b main >/dev/null
git config user.name "xgit-smoke"
git config user.email "xgit-smoke@example.com"

cat > main.go <<'GO'
package main

func Add(a, b int) int {
	return a + b
}
GO

git add main.go
git commit -m "init" >/dev/null

cat > main_test.go <<'GO'
package main

import "testing"

func TestAdd(t *testing.T) {
	if Add(1, 2) != 3 {
		t.Fatalf("unexpected")
	}
}
GO

git add main_test.go
git commit -m "add test" >/dev/null

echo "[3/8] init config (mock provider)"
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" init --provider mock --non-interactive


echo "[4/8] run read-only AI commands"
echo "// smoke" >> main.go
git add main.go
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" commit >/dev/null

cat > main.go <<'GO'
package main

func Add(a, b int) int {
	if a == 0 {
		return b
	}
	return a + b
}
GO

XDG_CONFIG_HOME="$CFG_HOME" "$BIN" enhance --focus readability >/dev/null
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" explain file main.go >/dev/null
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" why Add >/dev/null
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" doc >/dev/null
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" map >/dev/null

git add -A
git commit -m "refactor" >/dev/null

cat > main.go <<'GO'
package main

func Add(a, b int) int {
	return a - b
}
GO
git add main.go
git commit -m "introduce bug" >/dev/null

echo "[5/8] hist-debug json"
HIST_JSON="$(XDG_CONFIG_HOME="$CFG_HOME" "$BIN" hist-debug --good HEAD~1 --bad HEAD --test "go test ./..." --format json)"
echo "$HIST_JSON" | grep -q '"analysis"'
echo "$HIST_JSON" | grep -q '"analyzed_commit"'

echo "[6/8] feature stash/pop"
echo "// stash" >> main.go
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" feature stash demo main.go >/dev/null
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" feature list >/dev/null
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" feature apply demo >/dev/null


echo "[7/8] env checks"
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" sync --write-report=false >/dev/null
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" doctor >/dev/null
XDG_CONFIG_HOME="$CFG_HOME" "$BIN" version >/dev/null


echo "[8/8] done"
echo "Smoke test passed"
