#!/usr/bin/env bash
# Usage: install.sh BINARY DEST_DIR
# Installs kenno into DEST_DIR and links the legacy name gum -> kenno so
# existing cron jobs and scripts keep working.
#
# kenno never shadows or overwrites another gum (charmbracelet/gum). A gum that
# is an old build of this tool (it has `projects` and `dirs` commands, which
# Charm's gum does not) is replaced in DEST_DIR, with a backup, and reported
# elsewhere on PATH, so no stale binary keeps writing a second index.
# Note: under sudo, PATH is root's, so a user's gum may go unnoticed.
set -euo pipefail
src=$1 dest=$2
install -m 0755 "$src" "$dest/kenno"
echo "kenno installed to $dest/kenno"

is_pre_rename_gum() {
  [ -x "$1" ] && ! [ -L "$1" ] &&
    "$1" projects --help >/dev/null 2>&1 && "$1" dirs --help >/dev/null 2>&1
}

link="$dest/gum"
if [ -L "$link" ] && [ "$(readlink "$link")" = kenno ]; then
  exit 0
fi
if is_pre_rename_gum "$link"; then
  mv "$link" "$link.pre-kenno"
  echo "moved the pre-rename gum to $link.pre-kenno"
fi

# Any other gum still on PATH?
other=""
while IFS= read -r g; do
  [ "$g" = "$link" ] && continue
  if is_pre_rename_gum "$g"; then
    echo "warning: $g is a pre-rename build of this tool; remove it or replace it with a link to kenno"
  else
    other=$g
  fi
done < <(type -ap gum 2>/dev/null | awk '!seen[$0]++')

if [ -e "$link" ] || [ -L "$link" ] || [ -n "$other" ]; then
  echo "another gum is installed; not linking gum -> kenno (update scripts to call kenno)"
  exit 0
fi
ln -s kenno "$link"
echo "linked $link -> kenno (legacy name; prefer kenno)"
