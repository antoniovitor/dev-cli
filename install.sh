#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'HELP'
Usage: ./install.sh [--binary-only]

Install bin/dev in ~/.local/bin, configure local DNS if needed,
sync registrations, and run dev doctor. Run this as your regular user. Setup requests sudo.

  --binary-only  Install the executable without changing DNS or services
  -h, --help     Show this help
HELP
}

fail() {
  printf 'install.sh: %s\n' "$*" >&2
  exit 1
}

full_install=true
setup=false
for option in "$@"; do
  case "$option" in
    --binary-only) full_install=false ;;
    -h|--help) usage; exit 0 ;;
    *) usage >&2; fail "Unknown option $option" ;;
  esac
done

(( EUID != 0 )) || fail "Run as your regular user without sudo."
[[ $OSTYPE == linux* ]] || fail "dev currently supports Linux."
cd -- "$(dirname -- "${BASH_SOURCE[0]}")"

[[ -f bin/dev && -x bin/dev ]] || fail "Missing executable bin/dev. Run ./build.sh first."

required=(install)
if $full_install; then
  required+=(sbx resolvectl)
  if bin/dev doctor --dns-only >/dev/null 2>&1; then
    echo "Local DNS is already configured. Skipping setup."
  else
    setup=true
    required+=(sudo systemctl ip)
  fi
fi
for tool in "${required[@]}"; do
  command -v "$tool" >/dev/null || fail "Missing required command: $tool"
done

bin_dir="${HOME:?}/.local/bin"
target="$bin_dir/dev"
# Recognize the Go module path embedded in previous builds without requiring Go.
if [[ -e $target || -L $target ]]; then
  if [[ -L $target || ! -f $target ]] ||
    ! LC_ALL=C grep -aq $'path\tdev-cli$' "$target"; then
    fail "Refusing to replace an unrecognized file or symlink at $target."
  fi
fi

# Stage on the same filesystem so a failed install leaves the current CLI intact.
mkdir -p -- "$bin_dir"
stage=$(mktemp -d "$bin_dir/.dev-install.XXXXXXXX")
trap 'rm -rf -- "$stage"' EXIT
install -m 0755 -- bin/dev "$stage/dev"
"$stage/dev" --help >/dev/null
mv -fT -- "$stage/dev" "$target"
printf 'Installed %s\n' "$target"

if [[ $(command -v dev || true) != "$target" ]]; then
  echo 'To use this version in your shell, run: export PATH="$HOME/.local/bin:$PATH"'
fi

if $setup; then
  echo "Configuring local DNS and systemd services..."
  "$target" setup || fail "The binary is installed. Fix the setup error and rerun ./install.sh."
fi
if $full_install; then
  "$target" domains sync || fail "The binary is installed. Resolve the sync error, then run dev domains sync and dev doctor."
  "$target" doctor || fail "Installation finished with failed checks. Run dev doctor after resolving them."
fi
