#!/usr/bin/env bash
# Tests for scripts/install.sh (BR-002 KR-2): install kenno, and link the
# legacy name gum only when it would not shadow another gum (charmbracelet/gum).
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
fail=0
# Fakes: Charm's gum has no projects/dirs commands; our pre-rename gum does.
check() { if eval "$2"; then echo "ok   $1"; else echo "FAIL $1"; fail=1; fi; }

setup() {
  tmp=$(mktemp -d); bin="$tmp/bin"; other="$tmp/other"; mkdir -p "$bin" "$other"
  printf '#!/bin/sh\necho kenno\n' > "$tmp/kenno"; chmod +x "$tmp/kenno"
}

setup
PATH="$bin:/usr/bin:/bin" "$here/install.sh" "$tmp/kenno" "$bin" >/dev/null
check "installs kenno" '[ -x "$bin/kenno" ]'
check "links gum to kenno when no other gum exists" '[ "$(readlink "$bin/gum")" = kenno ]'

setup
printf '#!/bin/sh\ncase "$1" in projects|dirs) exit 1;; esac\necho charm\n' > "$other/gum"; chmod +x "$other/gum"
PATH="$bin:$other:/usr/bin:/bin" "$here/install.sh" "$tmp/kenno" "$bin" >/dev/null
check "does not link gum when another gum is on PATH" '[ ! -e "$bin/gum" ]'

setup
printf '#!/bin/sh\ncase "$1" in projects|dirs) exit 1;; esac\necho charm\n' > "$bin/gum"; chmod +x "$bin/gum"
PATH="$bin:/usr/bin:/bin" "$here/install.sh" "$tmp/kenno" "$bin" >/dev/null
check "never overwrites a gum in the install dir" '[ "$("$bin/gum")" = charm ]'

setup
ln -s kenno "$bin/gum"
PATH="$bin:/usr/bin:/bin" "$here/install.sh" "$tmp/kenno" "$bin" >/dev/null
check "keeps its own earlier gum link on reinstall" '[ "$(readlink "$bin/gum")" = kenno ]'

# An old build of this tool, installed as gum before the rename, is ours:
# replace it with the link (keeping a backup) instead of splitting the index.
setup
printf '#!/bin/sh\ncase "$1" in projects|dirs) exit 0;; esac\necho old-gum-indexer\n' > "$bin/gum"; chmod +x "$bin/gum"
PATH="$bin:/usr/bin:/bin" "$here/install.sh" "$tmp/kenno" "$bin" >/dev/null
check "replaces our own pre-rename gum with the link" '[ "$(readlink "$bin/gum")" = kenno ]'
check "keeps a backup of the pre-rename gum" '[ -x "$bin/gum.pre-kenno" ]'

setup
printf '#!/bin/sh\ncase "$1" in projects|dirs) exit 0;; esac\necho old-gum-indexer\n' > "$other/gum"; chmod +x "$other/gum"
out=$(PATH="$bin:$other:/usr/bin:/bin" "$here/install.sh" "$tmp/kenno" "$bin")
check "warns about our pre-rename gum elsewhere on PATH" '[[ "$out" == *"$other/gum"* ]]'
check "leaves a pre-rename gum outside the install dir alone" '[ ! -L "$other/gum" ]'

exit $fail
