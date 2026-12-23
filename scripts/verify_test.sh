#!/usr/bin/env bash
#
# verify_test.sh — hermetic tests for scripts/verify.sh (ideas/ isolation and docs/ GFM tables).
#
# Each case copies the repository into a fresh temporary git repository and runs
# `bash scripts/verify.sh` against it. Needs jv, mikefarah/yq v4, jq, awk, git.

set -uo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

pass=0
fail=0
ok() {
  printf '  ✓ %s\n' "$1"
  pass=$((pass + 1))
}
bad() {
  printf '  ✗ %s\n     %s\n' "$1" "$2"
  fail=$((fail + 1))
}
check() { if [ "$2" -eq 0 ]; then ok "$1"; else bad "$1" "$3"; fi; }

new_copy() { # name -> prints path to isolated git repo copy
  local d="$tmp/$1"
  mkdir -p "$d"
  tar -C "$repo_root" --exclude=.git -cf - . | tar -C "$d" -xf -
  (
    cd "$d" || exit 1
    git init -q
    git add -A
    git -c user.name=test -c user.email=test@example.com commit -qm init
  )
  printf '%s\n' "$d"
}

run_verify() {
  (cd "$1" && bash scripts/verify.sh 2>&1)
}

# Leaves the published documents with exactly the given number of GFM tables, wherever the
# documentation keeps its own: every table row goes, every file stays, so no link breaks.
set_tables() { # repo_dir, tables in README.md, tables in docs/tables.md
  local d="$1" f i
  while IFS= read -r -d '' f; do
    awk '!/^[ \t]*\|/' "$f" >"$f.tmp" && mv "$f.tmp" "$f"
  done < <(find "$d/README.md" "$d/docs" -name '*.md' -print0)
  for ((i = 0; i < $2; i++)); do
    printf '\n| a | b |\n|---|---|\n| 1 | 2 |\n' >>"$d/README.md"
  done
  printf '# Tables\n' >"$d/docs/tables.md"
  for ((i = 0; i < $3; i++)); do
    printf '\n| a | b |\n|---|---|\n| 1 | 2 |\n' >>"$d/docs/tables.md"
  done
}

echo "verify.sh"

# T1: baseline passes
d="$(new_copy baseline)"
out="$(run_verify "$d")"
rc=$?
check "T1 baseline repository passes verify.sh" "$rc" "rc=$rc: $out"

# T2: git rm -r ideas keeps verify.sh green
d="$(new_copy rm-ideas)"
if (cd "$d" && git rm -qr ideas); then
  out="$(run_verify "$d")"
  rc=$?
  check "T2 git rm -r ideas passes verify.sh" "$rc" "rc=$rc: $out"
else
  bad "T2 git rm -r ideas passes verify.sh" "ideas/ directory does not exist"
fi

# T3: README linking into ideas/ fails
d="$(new_copy readme-leak)"
printf '\n[leak](ideas/ideas.md)\n' >>"$d/README.md"
out="$(run_verify "$d")"
rc=$?
check "T3 README.md link into ideas/ fails" "$([ "$rc" -ne 0 ] && grep -q 'links into ideas/' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

# T4: docs/ linking into ideas/ fails
d="$(new_copy docs-leak)"
mkdir -p "$d/docs"
printf '# Guide\n\n[leak](../ideas/ideas.md)\n' >"$d/docs/guide.md"
out="$(run_verify "$d")"
rc=$?
check "T4 docs/ link into ideas/ fails" "$([ "$rc" -ne 0 ] && grep -q 'links into ideas/' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

# T5: non-markdown file under ideas/ fails
d="$(new_copy ideas-stray)"
mkdir -p "$d/ideas"
printf 'stray\n' >"$d/ideas/stray.txt"
out="$(run_verify "$d")"
rc=$?
check "T5 non-markdown file under ideas/ fails" "$([ "$rc" -ne 0 ] && grep -q 'non-markdown file(s) under ideas/' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

# T6: unbalanced idea entry in ideas/ideas.md fails
d="$(new_copy ideas-unbalanced)"
if [ -f "$d/ideas/ideas.md" ]; then
  printf '\n**Unbalanced idea**\n\nMissing requirement line.\n' >>"$d/ideas/ideas.md"
  out="$(run_verify "$d")"
  rc=$?
  check "T6 unbalanced ideas/ideas.md entry fails" "$([ "$rc" -ne 0 ] && grep -q 'ideas/ideas.md:.*Would need' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"
else
  bad "T6 unbalanced ideas/ideas.md entry fails" "ideas/ideas.md does not exist"
fi

# T7: docs/index.md linked from README.md passes
d="$(new_copy docs-open)"
mkdir -p "$d/docs"
printf '# OpenNFR Docs\n\nPublished documentation home.\n' >"$d/docs/index.md"
printf '\nSee [Docs](docs/index.md).\n' >>"$d/README.md"
out="$(run_verify "$d")"
rc=$?
check "T7 README.md linking into docs/index.md passes" "$rc" "rc=$rc: $out"

# T8: ideas/ideas.md linking out into docs/index.md passes
d="$(new_copy ideas-outlink)"
if [ -f "$d/ideas/ideas.md" ]; then
  mkdir -p "$d/docs"
  printf '# OpenNFR Docs\n' >"$d/docs/index.md"
  printf '\nSee [Docs](../docs/index.md) for context.\n' >>"$d/ideas/ideas.md"
  out="$(run_verify "$d")"
  rc=$?
  check "T8 ideas/ideas.md linking out into docs/index.md passes" "$rc" "rc=$rc: $out"
else
  bad "T8 ideas/ideas.md linking out into docs/index.md passes" "ideas/ideas.md does not exist"
fi

# T9: the tables of README.md and docs/ count together, and 15 of them are enough
d="$(new_copy tables-enough)"
set_tables "$d" 1 14
out="$(run_verify "$d")"
rc=$?
check "T9 15 GFM tables across README.md and docs/ pass" "$([ "$rc" -eq 0 ] && grep -q 'GFM tables: 15 well-formed' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

# T10: malformed GFM table in docs/reference.md fails
d="$(new_copy docs-bad-table)"
mkdir -p "$d/docs"
printf '# Ref\n\n| a | b |\n|---|---|\n| only-one |\n' >"$d/docs/reference.md"
out="$(run_verify "$d")"
rc=$?
check "T10 malformed GFM table in docs/reference.md fails" "$([ "$rc" -ne 0 ] && grep -q 'docs/reference.md.*GFM tables malformed' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

# T11: one table fewer across README.md and docs/ fails
d="$(new_copy tables-floor)"
set_tables "$d" 1 13
out="$(run_verify "$d")"
rc=$?
check "T11 14 GFM tables across README.md and docs/ fail" "$([ "$rc" -ne 0 ] && grep -q 'scanned 14 GFM tables.*expected >= 15' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

# T12: broken markdown link inside docs/index.md fails
d="$(new_copy docs-broken-link)"
mkdir -p "$d/docs"
printf '# Docs\n\n[broken](missing.md)\n' >"$d/docs/index.md"
out="$(run_verify "$d")"
rc=$?
check "T12 broken markdown link in docs/index.md fails" "$([ "$rc" -ne 0 ] && grep -q 'docs/index.md -> missing.md (missing)' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

# T13: non-English text inside docs/index.md fails
d="$(new_copy docs-cyrillic)"
mkdir -p "$d/docs"
printf '# Docs\n\n\320\277\321\200\320\270\320\262\320\265\321\202\n' >"$d/docs/index.md"
out="$(run_verify "$d")"
rc=$?
check "T13 non-English text in docs/index.md fails" "$([ "$rc" -ne 0 ] && grep -q 'non-English text in docs/index.md' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

printf '\n%d passed, %d failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
