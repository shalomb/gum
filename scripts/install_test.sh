#!/usr/bin/env bash
# Tests for scripts/install.sh (BR-002 KR-2): install kenno, and link the
# legacy name gum only when it would not shadow another gum (charmbracelet/gum).
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
fail=0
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
printf '#!/bin/sh\necho charm\n' > "$other/gum"; chmod +x "$other/gum"
PATH="$bin:$other:/usr/bin:/bin" "$here/install.sh" "$tmp/kenno" "$bin" >/dev/null
check "does not link gum when another gum is on PATH" '[ ! -e "$bin/gum" ]'

setup
printf '#!/bin/sh\necho charm\n' > "$bin/gum"; chmod +x "$bin/gum"
PATH="$bin:/usr/bin:/bin" "$here/install.sh" "$tmp/kenno" "$bin" >/dev/null
check "never overwrites a gum in the install dir" '[ "$("$bin/gum")" = charm ]'

setup
ln -s kenno "$bin/gum"
PATH="$bin:/usr/bin:/bin" "$here/install.sh" "$tmp/kenno" "$bin" >/dev/null
check "keeps its own earlier gum link on reinstall" '[ "$(readlink "$bin/gum")" = kenno ]'

exit $fail
