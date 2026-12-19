#!/usr/bin/env bash
# verify_english_test.sh — the English scan of scripts/verify.sh reads every file the repository publishes, whatever its
# extension (BCKLG-283): Cyrillic in the schema or in an issue form fails the gate, which names the file and the line.
# Hermetic: each case runs the gate itself on a throwaway copy of the working tree.
set -uo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

pass=0
fail=0
check() {
  local description=$1
  shift
  if "$@"; then
    printf '  PASS %s\n' "$description"
    pass=$((pass + 1))
  else
    printf '  FAIL %s\n' "$description" >&2
    fail=$((fail + 1))
  fi
}

# Written as escapes: spelled out, the word would fail the gate on this very file.
CYRILLIC=$(printf '\320\237\321\200\320\276\320\261\320\260')

copy() { # <name> -> $tree, a repository holding the working tree's files
  tree="$tmp/$1"
  mkdir "$tree"
  (
    cd "$ROOT" || exit 1
    git ls-files -z --cached --others --exclude-standard |
      while IFS= read -r -d '' f; do [ ! -e "$f" ] || printf '%s\0' "$f"; done |
      tar --null -T - -cf -
  ) | tar -xf - -C "$tree"
  git -C "$tree" init -q
  git -C "$tree" add -A
}
gate() { (cd "$tree" && bash scripts/verify.sh) >"$tree.out" 2>&1; }
refused() { # <file:line> -> the gate fails, and for that line
  ! gate && grep -Fqx "  FAIL  non-English text in $1" "$tree.out"
}
taint() { # <file> <pattern> -> puts the word after the first match; prints the line it is on
  local line
  line=$(grep -nE -m1 -- "$2" "$tree/$1" | cut -d: -f1)
  [ -n "$line" ] || return 1
  W="$CYRILLIC" P="$2" N="$line" perl -i -pe 's/($ENV{P})/$1$ENV{W} / if $. == $ENV{N}' "$tree/$1"
  echo "$line"
}

copy clean
check 'the tree as it is passes' gate

schema=schema/opennfr.io/v1/requirementset.schema.json
copy schema
line=$(taint "$schema" '"description": "')
check 'Cyrillic in a description of the schema fails the gate, by file and line' refused "$schema:$line"

form=.github/ISSUE_TEMPLATE/naming.yml
copy form
line=$(taint "$form" 'label: ')
check 'Cyrillic in a label of an issue form fails the gate, by file and line' refused "$form:$line"

copy untracked
printf 'plain\n%s\n' "$CYRILLIC" >"$tree/NOTICE"
check 'so does a new file with no extension, before it is committed' refused 'NOTICE:2'

printf '%d passed, %d failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
