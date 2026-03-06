#!/usr/bin/env sh
set -eu

REPO="${XGIT_REPO:-hjun1052/xgit}"
VERSION="${XGIT_VERSION:-latest}"
BIN_DIR="${XGIT_BIN_DIR:-$HOME/.local/bin}"
PROVIDER="${XGIT_PROVIDER:-openai}"
API_KEY_ENV="${XGIT_API_KEY_ENV:-}"
RUN_INIT=1
STAR_REMINDER=0

usage() {
  cat <<USAGE
xgit installer (macOS/Linux)

Usage: install.sh [options]
  --repo <owner/repo>        GitHub repo (default: $REPO)
  --version <tag|latest>     Release version (default: $VERSION)
  --bin-dir <dir>            Install directory (default: $BIN_DIR)
  --provider <name>          Init provider (default: $PROVIDER)
  --api-key-env <ENV_NAME>   Init API key env var name
  --skip-init                Skip initial xgit config
  -h, --help                 Show help

Env vars: XGIT_REPO, XGIT_VERSION, XGIT_BIN_DIR, XGIT_PROVIDER, XGIT_API_KEY_ENV
USAGE
}

repo_url() {
  printf "https://github.com/%s" "$REPO"
}

prompt_star() {
  STAR_URL="$(repo_url)"
  if [ "${XGIT_SKIP_STAR_PROMPT:-0}" = "1" ]; then
    echo "Star prompt skipped (XGIT_SKIP_STAR_PROMPT=1)."
    return
  fi

  if ! command -v gh >/dev/null 2>&1; then
    STAR_REMINDER=1
    return
  fi
  if ! gh auth status >/dev/null 2>&1; then
    STAR_REMINDER=1
    return
  fi

  answer="n"
  if [ -r /dev/tty ]; then
    printf "\nIf xgit helped, would you like to star %s ? [y/N]: " "$STAR_URL" > /dev/tty
    if ! read -r answer < /dev/tty; then
      answer="n"
    fi
  fi

  answer_lc="$(printf "%s" "$answer" | tr '[:upper:]' '[:lower:]')"
  case "$answer_lc" in
    y|yes)
      if gh api -X PUT "user/starred/$REPO" --silent >/dev/null 2>&1; then
        echo "Thanks! Star added via GitHub CLI."
      else
        STAR_REMINDER=1
      fi
      ;;
    *)
      :
      ;;
  esac
}

print_star_reminder() {
  if [ "$STAR_REMINDER" -eq 1 ]; then
    echo
    echo "⭐ Want to support xgit? Please star here: $(repo_url)"
  fi
}

print_setup_guide() {
  echo
  echo "Next: quick setup guide"
  echo "1) Verify install"
  echo "   xgit version"
  echo
  echo "2) Provider setup"
  if [ "$RUN_INIT" -eq 1 ]; then
    echo "   Already initialized with provider: $PROVIDER"
  else
    if [ -n "$API_KEY_ENV" ]; then
      echo "   xgit init --provider $PROVIDER --api-key-env $API_KEY_ENV --non-interactive"
    else
      echo "   xgit init --provider $PROVIDER --non-interactive"
    fi
  fi
  echo "   # examples"
  echo "   xgit config set provider codex-cli"
  echo "   xgit config set provider openai"
  echo "   xgit config set api-key-env openai OPENAI_API_KEY"
  echo
  echo "3) Validate environment"
  echo "   xgit doctor"
  echo
  echo "4) Try core workflows"
  echo "   xgit review --base main"
  echo "   xgit merge"
  echo "   xgit hist-debug --good <good-rev> --bad HEAD --test \"go test ./...\""
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --repo)
      REPO="$2"; shift 2 ;;
    --version)
      VERSION="$2"; shift 2 ;;
    --bin-dir)
      BIN_DIR="$2"; shift 2 ;;
    --provider)
      PROVIDER="$2"; shift 2 ;;
    --api-key-env)
      API_KEY_ENV="$2"; shift 2 ;;
    --skip-init)
      RUN_INIT=0; shift ;;
    -h|--help)
      usage; exit 0 ;;
    *)
      echo "Unknown option: $1" >&2
      usage
      exit 1 ;;
  esac
done

if ! command -v curl >/dev/null 2>&1; then
  echo "curl is required" >&2
  exit 1
fi

if ! command -v tar >/dev/null 2>&1; then
  echo "tar is required" >&2
  exit 1
fi

OS_RAW="$(uname -s)"
ARCH_RAW="$(uname -m)"

case "$OS_RAW" in
  Darwin) OS="darwin" ;;
  Linux) OS="linux" ;;
  *)
    echo "Unsupported OS: $OS_RAW" >&2
    exit 1 ;;
esac

case "$ARCH_RAW" in
  x86_64|amd64) ARCH="amd64" ;;
  arm64|aarch64) ARCH="arm64" ;;
  *)
    echo "Unsupported architecture: $ARCH_RAW" >&2
    exit 1 ;;
esac

if [ "$VERSION" = "latest" ]; then
  VERSION="$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n1)"
  if [ -z "$VERSION" ]; then
    echo "Failed to resolve latest release for $REPO" >&2
    exit 1
  fi
fi

VERSION_NO_V="${VERSION#v}"
ASSET="xgit_${VERSION_NO_V}_${OS}_${ARCH}.tar.gz"
URL="https://github.com/$REPO/releases/download/$VERSION/$ASSET"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

ARCHIVE="$TMP_DIR/$ASSET"

echo "Downloading $URL"
curl -fL "$URL" -o "$ARCHIVE"

tar -xzf "$ARCHIVE" -C "$TMP_DIR"
BIN_SRC="$TMP_DIR/xgit"

if [ ! -f "$BIN_SRC" ]; then
  echo "Downloaded archive did not contain xgit binary" >&2
  exit 1
fi

mkdir -p "$BIN_DIR"
cp "$BIN_SRC" "$BIN_DIR/xgit"
chmod +x "$BIN_DIR/xgit"

echo "Installed xgit to $BIN_DIR/xgit"

case ":$PATH:" in
  *":$BIN_DIR:"*) : ;;
  *)
    echo "Add this to your shell profile:"
    echo "  export PATH=\"$BIN_DIR:\$PATH\"" ;;
esac

if [ "$RUN_INIT" -eq 1 ]; then
  INIT_ARGS="--provider $PROVIDER --non-interactive"
  if [ -n "$API_KEY_ENV" ]; then
    INIT_ARGS="$INIT_ARGS --api-key-env $API_KEY_ENV"
  fi
  # shellcheck disable=SC2086
  "$BIN_DIR/xgit" init $INIT_ARGS
  echo "Initial setup completed."
fi

prompt_star
print_setup_guide
print_star_reminder
