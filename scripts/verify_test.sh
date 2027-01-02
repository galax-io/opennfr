#!/usr/bin/env bash
#
# verify_test.sh — hermetic tests for scripts/verify.sh (ideas/ isolation, docs/ GFM tables,
# the selector examples and the conformance cases).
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

# Keeps the first case of every conformance folder: the gate runs once for each test here, and
# only the baseline needs the whole set.
trim_conformance() { # repo_dir
  local dir first
  for dir in "$1"/conformance/{requirementset,evaluationreport}/{valid,invalid}; do
    first="$(find "$dir" -name '*.yaml' | LC_ALL=C sort | head -1)"
    find "$dir" -type f ! -name "$(basename "$first" .yaml).*" -delete
  done
  for dir in "$1"/conformance/pair/{valid,invalid}; do
    first="$(find "$dir" -mindepth 1 -maxdepth 1 -type d | LC_ALL=C sort | head -1)"
    find "$dir" -mindepth 1 -maxdepth 1 -type d ! -path "$first" -exec rm -rf {} +
  done
}

new_copy() { # name, "whole" to keep every conformance case -> prints path to isolated git repo copy
  local d="$tmp/$1"
  mkdir -p "$d"
  tar -C "$repo_root" --exclude=.git -cf - . | tar -C "$d" -xf -
  [ "${2:-}" = whole ] || trim_conformance "$d"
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

# Leaves the published documents with the given number of GFM tables, plus the two the selector
# examples are read from: every other table row goes, every file stays, so no link breaks.
set_tables() { # repo_dir, tables in README.md, tables in docs/tables.md
  local d="$1" f i
  while IFS= read -r -d '' f; do
    awk '
      /^<!-- selector-(run|examples) -->$/ { keep = 1; seen = 0; print; next }
      /^[ \t]*\|/ { if (keep) { seen = 1; print }; next }
      keep && seen { keep = 0 }
      { print }
    ' "$f" >"$f.tmp" && mv "$f.tmp" "$f"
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
d="$(new_copy baseline whole)"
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
set_tables "$d" 1 12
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
set_tables "$d" 1 11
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

reference=docs/reference/requirement-set.md

# Replaces exactly one whole line, and fails when the line is not there once.
swap_line() { # file, line, replacement
  awk -v from="$2" -v to="$3" '$0 == from { print to; n++; next } { print } END { exit n != 1 }' "$1" >"$1.tmp" && mv "$1.tmp" "$1"
}

broken_example() { # case name, line, replacement, expected message
  local d out rc
  d="$(new_copy "example-${1%% *}")"
  if ! swap_line "$d/$reference" "$2" "$3"; then
    bad "$1" "the line to change is not in $reference once: $2"
    return
  fi
  out="$(run_verify "$d")"
  rc=$?
  check "$1" "$([ "$rc" -ne 0 ] && grep -qF -- "$4" <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"
}

# T14: the gate reads the selector examples
d="$(new_copy examples-read)"
out="$(run_verify "$d")"
rc=$?
check "T14 the selector examples are read and agree" "$([ "$rc" -eq 0 ] && grep -qE 'selector examples: [0-9]+ rows agree with the rule' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

broken_example "T15 a wrong pick fails" \
  '| `{loadtest.request.name: POST /checkout}` | | `r1` | 1 |' \
  '| `{loadtest.request.name: POST /checkout}` | | `r1 r2` | 1 |' \
  'the rule gives picks r1 and 1 statements'

broken_example "T16 a wrong number of statements fails" \
  '| `{loadtest.request.name: "*"}` | | `r1 r2 r3 r4 r5 r6` | 5 |' \
  '| `{loadtest.request.name: "*"}` | | `r1 r2 r3 r4 r5 r6` | 4 |' \
  'the rule gives picks r1 r2 r3 r4 r5 r6 and 5 statements'

broken_example "T17 a missing examples table fails" \
  '<!-- selector-examples -->' \
  '<!-- selector-examples-gone -->' \
  'no table marked <!-- selector-examples -->'

broken_example "T18 a rejected row the schema accepts fails" \
  '| `{}` | `bad: {loadtest.group.name: [Checkout]}` | `rejected` | |' \
  '| `{}` | `bad: {error.type: "*"}` | `rejected` | |' \
  'marked rejected, and the schema accepts it'

broken_example "T19 a request named without its group does not pick the grouped one" \
  '| `{loadtest.request.name: GET /test/id}` | | `none` | 1 |' \
  '| `{loadtest.request.name: GET /test/id}` | | `r3` | 1 |' \
  'the rule gives picks none and 1 statements'

# T20: the selector rule is written in one place
d="$(new_copy rule-restated)"
printf '\nAn absent group means the empty hierarchy.\n' >>"$d/GLOSSARY.md"
out="$(run_verify "$d")"
rc=$?
check "T20 the selector rule restated in GLOSSARY.md fails" "$([ "$rc" -ne 0 ] && grep -q 'selector rule restated in GLOSSARY.md' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

broken_example "T21 a row without a selector fails instead of being skipped" \
  '| `{}` | | `r1 r2 r3 r4 r5 r6` | 1 |' \
  '| | | `r1 r2 r3 r4 r5 r6` | 1 |' \
  'a row has no selector'

# T22: the rule restated across a wrapped and indented line is still found
d="$(new_copy rule-restated-wrapped)"
printf '\n- An absent group means the empty\n    hierarchy.\n' >>"$d/GLOSSARY.md"
out="$(run_verify "$d")"
rc=$?
check "T22 the selector rule restated across two lines fails" "$([ "$rc" -ne 0 ] && grep -q 'selector rule restated in GLOSSARY.md' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

broken_example "T23 a rejected row that states a number of statements fails" \
  '| `{}` | `bad: {loadtest.group.name: [Checkout]}` | `rejected` | |' \
  '| `{}` | `bad: {loadtest.group.name: [Checkout]}` | `rejected` | 1 |' \
  'a rejected row names a numerator and no statements'

broken_example "T24 an indented row is read, not the end of the table" \
  '| `{loadtest.request.name: "*"}` | `bad: {error.type: "*"}` | `r2 r5` | 5 |' \
  ' | `{loadtest.request.name: "*"}` | `bad: {error.type: "*"}` | `r2 r5` | 4 |' \
  'the rule gives picks r2 r5 and 5 statements'

# Adds a RequirementSet with one run guard, and a report of it whose requirement lists the given guards.
add_run_guard_pair() { # repo_dir, requirement guard name, report guards (YAML flow list)
  cat >"$1/examples/probe-set.yaml" <<YAML
apiVersion: opennfr.io/v1
kind: RequirementSet
metadata:
  name: probe-set
spec:
  guards:
    - {aggregation: rate, op: gte, threshold: 10, unit: "{request}/s"}
  requirements:
    - name: checkout
      selector: {loadtest.request.name: POST /checkout}
      guards:
        - {name: $2, aggregation: count, op: gte, threshold: 1, unit: "{request}"}
      criteria:
        - {metric: loadtest.request.duration, aggregation: p99, op: lte, threshold: 500, unit: ms}
YAML
  cat >"$1/examples/probe-report.yaml" <<YAML
apiVersion: opennfr.io/v1
kind: EvaluationReport
metadata:
  name: probe-report
spec:
  requirementSet:
    name: probe-set
  evaluator:
    name: example-evaluator
    version: "1.0.0"
  outcome: pass
  requirements:
    - name: checkout
      outcome: pass
      guards: $3
      criteria:
        - {predicateId: p99, op: lte, threshold: 500, unit: ms, actualValue: 100, outcome: pass}
YAML
}
own_guard='{predicateId: enough, op: gte, threshold: 1, unit: "{request}", actualValue: 9, outcome: pass}'
run_guard='{predicateId: rate, op: gte, threshold: 10, unit: "{request}/s", actualValue: 12, outcome: pass}'

# T25: a requirement guard may not take the identity of a run guard
d="$(new_copy run-guard-collision)"
add_run_guard_pair "$d" rate "[$run_guard]"
out="$(run_verify "$d")"
rc=$?
check "T25 a guard taking a run guard's identity fails" "$([ "$rc" -ne 0 ] && grep -q 'probe-set.yaml:.*checkout/guards: "rate" is taken by a run guard' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

# T26: a report must list the run guard on each requirement
d="$(new_copy run-guard-missing)"
add_run_guard_pair "$d" enough "[$own_guard]"
out="$(run_verify "$d")"
rc=$?
check "T26 a report without the run guard fails" "$([ "$rc" -ne 0 ] && grep -q 'probe-report.yaml:.*checkout/guards: run guard "rate" is missing' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

# T27: a set with a run guard and a report that lists it pass
d="$(new_copy run-guard-listed)"
add_run_guard_pair "$d" enough "[$run_guard, $own_guard]"
out="$(run_verify "$d")"
rc=$?
check "T27 a report listing the run guard passes" "$rc" "rc=$rc: $out"

# Adds a second requirement to the pair, listing the given run guard result.
add_second_requirement() { # repo_dir, report run guard
  cat >>"$1/examples/probe-set.yaml" <<YAML
    - name: cart
      selector: {loadtest.request.name: GET /cart}
      criteria:
        - {metric: loadtest.request.duration, aggregation: p99, op: lte, threshold: 500, unit: ms}
YAML
  cat >>"$1/examples/probe-report.yaml" <<YAML
    - name: cart
      outcome: pass
      guards: [$2]
      criteria:
        - {predicateId: p99, op: lte, threshold: 500, unit: ms, actualValue: 100, outcome: pass}
YAML
}

# T28: one run has one result of a run guard
d="$(new_copy run-guard-two-results)"
add_run_guard_pair "$d" enough "[$run_guard, $own_guard]"
add_second_requirement "$d" "${run_guard/actualValue: 12/actualValue: 13}"
out="$(run_verify "$d")"
rc=$?
check "T28 a run guard with two results fails" "$([ "$rc" -ne 0 ] && grep -q 'probe-report.yaml:.*run guard "rate" has more than one result' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

# T29: a violated run guard takes its requirement down
d="$(new_copy run-guard-violated)"
add_run_guard_pair "$d" enough "[{predicateId: rate, op: gte, threshold: 10, unit: \"{request}/s\", actualValue: 2, outcome: fail, reason: threshold-not-met}, $own_guard]"
sed -i.bak -e 's/^  outcome: pass$/  outcome: not-assertable/' -e 's/^      outcome: pass$/      outcome: not-assertable\n      reason: guard-violated/' -e 's/actualValue: 100, outcome: pass}/actualValue: 100, outcome: not-assertable, reason: guard-violated}/' "$d/examples/probe-report.yaml"
rm "$d/examples/probe-report.yaml.bak"
out="$(run_verify "$d")"
rc=$?
check "T29 a report of a violated run guard passes" "$rc" "rc=$rc: $out"

# T30: a report must not be checked against whichever of two equally named sets comes last
d="$(new_copy set-name-twice)"
add_run_guard_pair "$d" enough "[$run_guard, $own_guard]"
cp "$d/examples/probe-set.yaml" "$d/examples/probe-set-again.yaml"
out="$(run_verify "$d")"
rc=$?
check "T30 a report of a name two sets carry fails" "$([ "$rc" -ne 0 ] && grep -q 'probe-report.yaml:.*"probe-set" is the name of more than one set' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

# T31: a run guard with a name goes by the name
d="$(new_copy run-guard-named)"
add_run_guard_pair "$d" enough "[${run_guard/predicateId: rate/predicateId: reached}, $own_guard]"
swap_line "$d/examples/probe-set.yaml" \
  '    - {aggregation: rate, op: gte, threshold: 10, unit: "{request}/s"}' \
  '    - {name: reached, aggregation: rate, op: gte, threshold: 10, unit: "{request}/s"}'
out="$(run_verify "$d")"
rc=$?
check "T31 a report listing a named run guard passes" "$rc" "rc=$rc: $out"

# T32: a valid conformance case the gate rejects fails it
d="$(new_copy conformance-valid-rejected)"
sed 's/threshold:/treshold:/' "$d/examples/every-request-is-fast.yaml" >"$d/conformance/requirementset/valid/probe.yaml"
out="$(run_verify "$d")"
rc=$?
check "T32 a rejected valid case fails" "$([ "$rc" -ne 0 ] && grep -q 'requirementset/valid/probe.yaml must be accepted' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

# T33: an invalid conformance case the gate accepts fails it
d="$(new_copy conformance-invalid-accepted)"
cp "$d/examples/every-request-is-fast.yaml" "$d/conformance/requirementset/invalid/probe.yaml"
cp -R "$(find "$d/conformance/pair/valid" -mindepth 1 -maxdepth 1 -type d | head -1)" "$d/conformance/pair/invalid/probe"
out="$(run_verify "$d")"
rc=$?
check "T33 an accepted invalid case fails" "$([ "$rc" -ne 0 ] && grep -q 'requirementset/invalid/probe.yaml must be rejected' <<<"$out" && grep -q 'pair/invalid/probe must be rejected' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

# T34: a folder with no case fails instead of passing on nothing
d="$(new_copy conformance-empty)"
rm -rf "$d/conformance/evaluationreport/valid" "$d/conformance/pair/invalid"
out="$(run_verify "$d")"
rc=$?
check "T34 an empty case folder fails" "$([ "$rc" -ne 0 ] && grep -q 'evaluationreport/valid holds no case' <<<"$out" && grep -q 'pair/invalid holds no case' <<<"$out" && echo 0 || echo 1)" "rc=$rc: $out"

printf '\n%d passed, %d failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
