#!/usr/bin/env bash
# Usage: install.sh BINARY DEST_DIR
# Installs kenno into DEST_DIR. Also links the legacy name gum -> kenno so
# existing cron jobs keep working, unless another gum (charmbracelet/gum) is
# installed: kenno never shadows or overwrites it.
set -euo pipefail
src=$1 dest=$2
install -m 0755 "$src" "$dest/kenno"
echo "kenno installed to $dest/kenno"

link="$dest/gum"
if [ -L "$link" ] && [ "$(readlink "$link")" = kenno ]; then
  exit 0
fi
if [ -e "$link" ] || [ -L "$link" ] || command -v gum >/dev/null 2>&1; then
  echo "another gum is installed; not linking gum -> kenno (update scripts to call kenno)"
  exit 0
fi
ln -s kenno "$link"
echo "linked $link -> kenno (legacy name; prefer kenno)"
