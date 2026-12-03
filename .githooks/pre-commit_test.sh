#!/usr/bin/env bash
#
# pre-commit_test.sh — tests for what pre-commit does with an unformatted file of a commit.
#
# Hermetic: a repository in a temp directory, and stubs of shfmt and ruff whose one rule is "no two spaces in a row".
# The hook runs as git runs it, through `git commit` with core.hooksPath.

set -uo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

pass=0
fail=0
check() {
  if [ "$2" = "$3" ]; then
    printf '  ✓ %s\n' "$1"
    pass=$((pass + 1))
  else
    printf '  ✗ %s\n     expected [%s], got [%s]\n' "$1" "$3" "$2"
    fail=$((fail + 1))
  fi
}

mkdir -p "$tmp/bin" "$tmp/repo/.githooks"
# shfmt -i 2 -ci [-w] [file]: prints the formatted text of the file or of stdin, or writes the file with -w.
# A text that says SYNTAX cannot be parsed.
cat >"$tmp/bin/shfmt" <<'STUB'
#!/usr/bin/env bash
file="${!#}"
if [ -f "$file" ]; then src="$(cat -- "$file")"; else src="$(cat)"; fi
case "$src" in *SYNTAX*) exit 1 ;; esac
out="$(printf '%s\n' "$src" | sed 's/  */ /g')"
case " $* " in *' -w '*) printf '%s\n' "$out" >"$file" ;; *) printf '%s\n' "$out" ;; esac
STUB
# ruff format [--check] [--quiet] [--stdin-filename <name>] <file | ->: a file that says SYNTAX cannot be parsed
cat >"$tmp/bin/ruff" <<'STUB'
#!/usr/bin/env bash
check=0 file=
while [ $# -gt 0 ]; do
  case "$1" in
    format | --quiet) ;;
    --check) check=1 ;;
    --stdin-filename) shift ;;
    *) file="$1" ;;
  esac
  shift
done
if [ "$file" = - ]; then src="$(cat)"; else src="$(cat -- "$file")"; fi
case "$src" in *SYNTAX*) exit 2 ;; esac
if [ "$check" = 1 ]; then
  grep -q '  ' <<<"$src" && exit 1
  exit 0
fi
printf '%s\n' "$(sed 's/  */ /g' <<<"$src")" >"$file"
STUB
chmod +x "$tmp/bin/shfmt" "$tmp/bin/ruff"
cp "$here/pre-commit" "$here/format-check" "$tmp/repo/.githooks/"
chmod +x "$tmp/repo/.githooks/"*
export PATH="$tmp/bin:$PATH" GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null
cd "$tmp/repo" || exit 1
git init -q
git config user.email t@t
git config user.name t
echo 'one two' >kept.sh
git add kept.sh
git commit -qm base
git config core.hooksPath .githooks

commit() { # <git commit args...> -> exit code in $rc, output in $tmp/out
  rc=0
  git commit -qm c "$@" >"$tmp/out" 2>&1 || rc=$?
}
reset() {
  git reset -q --hard
  git clean -fdq -e .githooks
}
tracked_changes() { git status --short --untracked-files=no | tr -d '\n'; }

echo "pre-commit:"

printf 'a   b\n' >bad.py
printf 'c   d\n' >'bad one.sh'
git add bad.py 'bad one.sh'
commit
check "unformatted files: committed" "$rc" 0
check "unformatted Python: formatted in the commit" "$(git show HEAD:bad.py 2>/dev/null)" 'a b'
check "unformatted shell, a space in its name: formatted in the commit" "$(git show 'HEAD:bad one.sh' 2>/dev/null)" 'c d'
check "unformatted files: the working copy is the commit" "$(tracked_changes)" ""
check "unformatted files: said" "$(grep -c 'formatted bad one.sh' "$tmp/out")" 1
reset

printf 'x y\n' >good.py
git add good.py
commit
check "formatted file: committed" "$rc" 0
check "formatted file: nothing said" "$(cat "$tmp/out")" ""
reset

printf 'p   q\n' >part.py
git add part.py
printf 'p   q\nnot staged\n' >part.py
commit
check "unformatted file staged in part: refused" "$rc" 1
check "unformatted file staged in part: named" "$(grep -c '  part.py' "$tmp/out")" 1
check "unformatted file staged in part: the index is untouched" "$(git show :part.py)" 'p   q'
check "unformatted file staged in part: the working copy is untouched" "$(cat part.py)" "$(printf 'p   q\nnot staged')"
reset

printf 'p q\n' >part-good.py
git add part-good.py
printf 'p q\nnot   staged\n' >part-good.py
commit
check "formatted file staged in part: committed as staged" "$rc:$(git show HEAD:part-good.py 2>/dev/null)" '0:p q'
reset

printf 'one   three\n' >kept.sh
commit -a
check "commit -a: formatted in the commit" "$rc:$(git show HEAD:kept.sh)" '0:one three'
check "commit -a: the index and the working copy are the commit" "$(tracked_changes)" ""
reset

# `git commit <path>` commits from an index of its own: what the hook adds there never reaches the repository's index.
printf 'one   four\n' >kept.sh
commit kept.sh
check "commit <path> of an unformatted file: refused" "$rc" 1
check "commit <path> of an unformatted file: the working copy is untouched" "$(cat kept.sh)" 'one   four'
reset

printf 'SYNTAX   x\n' >broken.py
git add broken.py
commit
check "file the formatter cannot read: refused" "$rc" 1
check "file the formatter cannot read: named" "$(grep -c '  broken.py' "$tmp/out")" 1
reset

printf 'SYNTAX   x\n' >broken.sh
git add broken.sh
commit
check "shell file the formatter cannot read: refused" "$rc" 1
reset

# a symbolic link is refused, not formatted through the text of its target
ln -s 'x   y' link.sh
git add link.sh
commit
check "symlink with unformatted text: refused" "$rc" 1
reset

# a path under the exclusion is never touched
mkdir -p .specify
printf 'x   y\n' >.specify/kit.sh
git add .specify/kit.sh
commit
check "excluded path: committed as it is, and untouched" "$rc:$(git show HEAD:.specify/kit.sh):$(cat .specify/kit.sh)" '0:x   y:x   y'
reset

# a file outside the commit is left alone
printf 'u   v\n' >staged.py
git add staged.py
printf 'q   r\n' >outside.py
commit
check "a file outside the commit: the commit formats the staged file" "$rc:$(git show HEAD:staged.py)" '0:u v'
check "a file outside the commit: left alone" "$(cat outside.py):$(git status --short -- outside.py | tr -d '\n')" 'q   r:?? outside.py'
reset

printf 'a   b\n' >only.py
git add only.py
rc=0
bash .githooks/format-check --all >/dev/null 2>&1 || rc=$?
check "format-check --all, as CI runs it: refuses" "$rc" 1
check "format-check --all, as CI runs it: changes nothing" "$(cat only.py)" 'a   b'
reset

rc=0
bash .githooks/format-check --all >/dev/null 2>&1 || rc=$?
check "format-check --all, as CI runs it: passes when every tracked file is formatted" "$rc" 0

echo "pre-commit: $pass passed, $fail failed"
[ "$fail" = 0 ]
