#!/usr/bin/env bash
#
# verify.sh — lean CI gate for OpenNFR schemas, corpus, conformance cases, published docs tables,
# ideas/ isolation, and language.
#
# Uses standard CLI tools only (jv, mikefarah/yq v4, jq, awk, git) — no Python and no custom
# application code. Target reach (Gatling capability tables) is not checked here: it is not
# duplicated in bash.
#
# Usage: bash scripts/verify.sh

set -uo pipefail
cd "$(git rev-parse --show-toplevel 2>/dev/null || dirname "$(dirname "$0")")"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

fail=0
sec_fail=0
section() {
  sec_fail="$fail"
  printf '\n== %s\n' "$1"
}
ok() { printf '  ok    %s\n' "$1"; }
section_ok() {
  if [ "$fail" -eq "$sec_fail" ]; then
    ok "$1"
  fi
}
bad() {
  printf '  FAIL  %s\n' "$1"
  fail=1
}

REQ_SCHEMA="schema/opennfr.io/v1/requirementset.schema.json"
REPORT_SCHEMA="schema/opennfr.io/v1/evaluationreport.schema.json"
JV_VALIDATION_RE="jsonschema validation failed with "

# ---------------------------------------------------------------------------
section "Required CLI tools"
for tool in jv yq jq awk git base64; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    bad "$tool not found — gate cannot run"
  fi
done
if command -v yq >/dev/null 2>&1; then
  yq_ver="$(yq --version 2>&1 || true)"
  if ! printf '%s\n' "$yq_ver" | grep -q 'mikefarah/yq'; then
    bad "yq must be mikefarah/yq v4 (found: $yq_ver)"
  fi
fi
if [ "$fail" -ne 0 ]; then
  printf '\nFAIL\n'
  exit 1
fi
section_ok "jv, yq (mikefarah/yq v4), jq, awk, git, base64 available"

# ---------------------------------------------------------------------------
# Shared jq libraries.
read -r -d '' JQ_UNIQUE <<'JQ' || true
def duplicate_key_errs($section; $label; $list):
  reduce ($list // [])[] as $item ({seen: {}, errs: []};
    (if $label == "predicateId" then ($item.predicateId // "")
     elif $label == "req-predicate" then ($item.name // $item.aggregation // "")
     else ($item.name // "") end) as $id
    | if .seen[$id] then
        .errs += ["\($section): duplicate \($label) \($id | @json)"]
      else . end
    | .seen[$id] = true)
  | .errs;
JQ

read -r -d '' JQ_IDENTITY <<'JQ' || true
def predicate_id: .name // .aggregation // "";
def doc_identity:
  (.spec.guards // null) as $run
  | (($run // []) | map(predicate_id)) as $run_ids
  | (.spec.requirements // [])
  | reduce .[] as $req (
      (if $run == null then {lists: 0, errs: []}
       else {lists: 1, errs: duplicate_key_errs("spec.guards"; "req-predicate"; $run)} end);
      ($req.name // "(unnamed)") as $rn
      | reduce ("guards", "criteria") as $s (.;
          if ($req[$s] // null) != null then
            .lists += 1
            | .errs += duplicate_key_errs("\($rn)/\($s)"; "req-predicate"; $req[$s])
          else . end)
      | .errs += [($req.guards // [])[] | predicate_id as $id | select($run_ids | index($id))
                  | "\($rn)/guards: \($id | @json) is taken by a run guard"]);
JQ
JQ_IDENTITY="${JQ_UNIQUE}"$'\n'"${JQ_IDENTITY}"

read -r -d '' JQ_REPORT <<'JQ' || true
def valid_outcome: . == "pass" or . == "fail" or . == "not-assertable";
def rollup_outcomes:
  if length == 0 then error("rollup called with empty outcome list")
  elif any(valid_outcome | not) then error("rollup called with unknown outcome")
  elif any(. == "fail") then "fail"
  elif any(. == "not-assertable") then "not-assertable"
  else "pass" end;
def check_paths_rollup($rn; $section; $p):
  if (($p.paths // []) | length) > 0 then
    ([$p.paths[].outcome] | rollup_outcomes) as $exp
    | if $p.outcome != $exp then
        ["\($rn)/\($section)/\($p.predicateId): outcome \($p.outcome | @json) disagrees with paths[] roll-up (expected \($exp | @json))"]
      else [] end
  else [] end;
def doc_report_errors:
  (.spec.requirements // []) as $reqs
  | (duplicate_key_errs("spec.requirements"; "requirement"; $reqs)) as $dup_reqs
  | (reduce $reqs[] as $r ({errs: $dup_reqs};
      ($r.name // "") as $rn
      | .errs += duplicate_key_errs("\($rn)/guards"; "predicateId"; $r.guards)
      | .errs += duplicate_key_errs("\($rn)/criteria"; "predicateId"; $r.criteria)
      | .errs += ([($r.guards // [])[] | check_paths_rollup($rn; "guards"; .)] | add // [])
      | .errs += ([($r.criteria // [])[] | check_paths_rollup($rn; "criteria"; .)] | add // [])
      | (($r.guards // []) | map(.outcome)) as $g_out
      | ($r.criteria // []) as $crits
      | if ($g_out | any(. == "fail")) then
          .errs += ([$crits[] | select(.outcome != "not-assertable" or .reason != "guard-violated")
            | "\($rn)/criteria/\(.predicateId): failed guard requires criterion outcome 'not-assertable' with reason 'guard-violated'"])
          | .errs += ([$crits[] | (.paths // [])[] | select(.outcome != "not-assertable" or .reason != "guard-violated")
            | "\($rn)/criteria/paths: failed guard requires every path outcome 'not-assertable' with reason 'guard-violated'"])
          | if $r.outcome != "not-assertable" or $r.reason != "guard-violated" then
              .errs += ["\($rn): failed guard requires requirement outcome 'not-assertable' with reason 'guard-violated'"]
            else . end
        elif ($g_out | any(. == "not-assertable")) then
          .errs += ([$crits[] | select(.outcome == "pass")
            | "\($rn)/criteria/\(.predicateId): not-assertable guard forbids criterion outcome 'pass'"])
          | .errs += ([$crits[] | (.paths // [])[] | select(.outcome == "pass")
            | "\($rn)/criteria/paths: not-assertable guard forbids path outcome 'pass'"])
          | ([$crits[].outcome] | rollup_outcomes) as $cr
          | (if $cr == "fail" then "fail" else "not-assertable" end) as $exp
          | if $r.outcome != $exp then
              .errs += ["\($rn): outcome \($r.outcome | @json) disagrees with not-assertable guard and criteria roll-up (expected \($exp | @json))"]
            else . end
        elif ($crits | length) > 0 then
          ([$crits[].outcome] | rollup_outcomes) as $exp
          | if $r.outcome != $exp then
              .errs += ["\($rn): outcome \($r.outcome | @json) disagrees with criteria roll-up (expected \($exp | @json))"]
            else . end
        else . end)) as $res
  | ($res.errs
      + (if ($reqs | length) > 0 then
           ([$reqs[].outcome] | rollup_outcomes) as $exp
           | if .spec.outcome != $exp then
               ["spec.outcome \(.spec.outcome | @json) disagrees with requirements roll-up (expected \($exp | @json))"]
             else [] end
         else [] end));
def cross_doc_errors($reqsets):
  (.spec.requirementSet.name // "") as $rs_name
  | (.spec.requirements // []) as $reported
  | if $reqsets[$rs_name].ambiguous then
      ["requirementSet \($rs_name | @json) is the name of more than one set in examples/"]
    elif ($reqsets | has($rs_name)) then
      ($reqsets[$rs_name].requirements | sort) as $want
      | ([$reported[].name] | sort) as $got
      | (if $want != $got then
          ["requirementSet \($rs_name | @json) has requirements \($want | @json), report has \($got | @json)"]
        else [] end)
        + [$reqsets[$rs_name].runGuards[] as $id
           | [$reported[] | {name, results: [(.guards // [])[] | select(.predicateId == $id) | del(.displayName)]}] as $listed
           | (($listed[] | select(.results == []) | "\(.name)/guards: run guard \($id | @json) is missing"),
              (if [$listed[] | select(.results != []) | .results[0]] | unique | length > 1
               then "run guard \($id | @json) has more than one result" else empty end),
              (if [$listed[].results[] | select(has("paths"))] != []
               then "run guard \($id | @json) is not quantified, so it has no paths" else empty end))]
    else [] end;
JQ
JQ_REPORT="${JQ_UNIQUE}"$'\n'"${JQ_REPORT}"

# ---------------------------------------------------------------------------
# YAML-to-JSON invariant checker (returns 0 on clean doc, 1 with message on stdout).
check_yaml_json_invariants() {
  local f="$1"
  local cnt=""
  if ! yq -e 'true' "$f" >/dev/null 2>&1; then
    printf 'invalid or empty YAML\n'
    return 1
  fi
  if ! cnt="$(yq eval-all '[.] | length' "$f" 2>/dev/null)" || [ "$cnt" != "1" ]; then
    printf 'a file holds exactly one document\n'
    return 1
  fi
  if ! cnt="$(yq '[.. | select(kind == "map") | keys | select(length != (. | unique | length))] | length' "$f" 2>/dev/null)" || [ "$cnt" != "0" ]; then
    printf 'duplicate mapping key\n'
    return 1
  fi
  if ! cnt="$(yq '[.. | anchor | select(. != "")] + [.. | select(kind == "map") | keys | .[] | anchor | select(. != "")] | length' "$f" 2>/dev/null)" || [ "$cnt" != "0" ]; then
    printf 'YAML anchors are forbidden\n'
    return 1
  fi
  if ! cnt="$(yq '[.. | select(kind == "alias")] | length' "$f" 2>/dev/null)" || [ "$cnt" != "0" ]; then
    printf 'YAML aliases are forbidden\n'
    return 1
  fi
  if ! cnt="$(yq '[.. | select(tag == "!!merge")] + [.. | select(kind == "map") | keys | .[] | select(tag == "!!merge")] | length' "$f" 2>/dev/null)" || [ "$cnt" != "0" ]; then
    printf 'YAML merge keys (<<) are forbidden\n'
    return 1
  fi
  if ! cnt="$(yq '[.. | select(tag == "!!timestamp")] + [.. | select(kind == "map") | keys | .[] | select(tag == "!!timestamp")] | length' "$f" 2>/dev/null)" || [ "$cnt" != "0" ]; then
    printf 'YAML timestamps are forbidden\n'
    return 1
  fi
  if ! cnt="$(yq '[.. | select(tag == "!!float" and ((. | to_string) | test("(?i)^[+-]?\\.(nan|inf)$")))] | length' "$f" 2>/dev/null)" || [ "$cnt" != "0" ]; then
    printf 'non-finite float has no JSON representation\n'
    return 1
  fi
  if ! cnt="$(yq '[.. | select(kind == "map") | keys | .[] | select(tag != "!!str")] | length' "$f" 2>/dev/null)" || [ "$cnt" != "0" ]; then
    printf 'non-string YAML mapping key has no JSON representation\n'
    return 1
  fi
  if ! cnt="$(yq '[.. | select(kind == "map") | keys | .[] | select(. == "<<")] | length' "$f" 2>/dev/null)" || [ "$cnt" != "0" ]; then
    printf 'literal "<<" mapping key is dropped by yq JSON conversion\n'
    return 1
  fi
  if ! yq -o=json "$f" 2>/dev/null | jq -e 'objects' >/dev/null 2>&1; then
    printf 'does not map to a JSON object\n'
    return 1
  fi
  return 0
}

section "YAML parses and maps one-to-one onto JSON"
# Self-test YAML->JSON checker first.
yaml_st_dir="$tmp/yaml_st"
mkdir -p "$yaml_st_dir"
printf 'a: 1\nb: "ok"\n' >"$yaml_st_dir/clean.yaml"
if err="$(check_yaml_json_invariants "$yaml_st_dir/clean.yaml")"; then
  :
else
  bad "YAML selftest rejected clean doc: $err"
fi
yaml_reject_case() {
  local name="$1" body="$2"
  printf '%b' "$body" >"$yaml_st_dir/$name.yaml"
  if check_yaml_json_invariants "$yaml_st_dir/$name.yaml" >/dev/null; then
    bad "YAML selftest accepted forbidden case: $name"
  fi
}
yaml_reject_case "value-anchor" 'a: &x 1\n'
yaml_reject_case "key-anchor" 'a: {&foo owner: perf}\n'
yaml_reject_case "alias" 'a: &x 1\nb: *x\n'
yaml_reject_case "merge-key" 'a: &x {k: 1}\nb: {<<: *x}\n'
yaml_reject_case "timestamp" 'd: 2026-12-21\n'
yaml_reject_case "nan" 'n: .nan\n'
yaml_reject_case "inf" 'n: .inf\n'
yaml_reject_case "neg-inf" 'n: -.inf\n'
yaml_reject_case "non-string-key" '1: a\n'
yaml_reject_case "quoted-merge-key" '"<<": "val"\n'
yaml_reject_case "multiple-documents" 'a: 1\n---\nb: 2\n'
yaml_reject_case "duplicate-key" 'a: {x: 1, x: 2}\n'

shopt -s nullglob
examples=(examples/*.yaml)
shopt -u nullglob
if [ "${#examples[@]}" -eq 0 ]; then
  bad "examples/ holds no YAML document"
else
  for f in "${examples[@]}"; do
    if err="$(check_yaml_json_invariants "$f")"; then
      ok "$f"
    else
      bad "$f: $err"
    fi
  done
fi
section_ok "YAML->JSON selftest (1 clean + 12 forbidden cases) and ${#examples[@]} example(s) passed"

# ---------------------------------------------------------------------------
section "Semantic checker self-tests"
if ! id_selftest="$(jq -rn "$JQ_IDENTITY"'
[
  {doc: {spec: {requirements: [{name: "r", criteria: [{aggregation: "rate"}, {aggregation: "rate"}]}]}}, want: 1, why: "dup unnamed criteria"},
  {doc: {spec: {requirements: [{name: "r", criteria: [{aggregation: "p95"}], guards: [{aggregation: "rate"}, {aggregation: "rate"}]}]}}, want: 1, why: "dup unnamed guards"},
  {doc: {spec: {requirements: [{name: "r", criteria: [{name: "peak", aggregation: "p95"}, {name: "peak", aggregation: "max"}]}]}}, want: 1, why: "colliding names"},
  {doc: {spec: {requirements: [{name: "r", criteria: [{name: "a", aggregation: "rate"}, {name: "b", aggregation: "rate"}]}]}}, want: 0, why: "distinct names"},
  {doc: {spec: {requirements: [{name: "r", criteria: [{aggregation: "rate"}, {name: "rate", aggregation: "count"}]}]}}, want: 1, why: "name collides with aggregation"},
  {doc: {spec: {requirements: [{name: "r", guards: [{aggregation: "rate"}], criteria: [{aggregation: "rate"}]}]}}, want: 0, why: "guard and criterion share id"},
  {doc: {spec: {guards: [{aggregation: "rate"}, {aggregation: "rate"}], requirements: [{name: "r", criteria: [{aggregation: "max"}]}]}}, want: 1, why: "dup run guards"},
  {doc: {spec: {guards: [{aggregation: "rate"}], requirements: [{name: "r", guards: [{aggregation: "rate"}], criteria: [{aggregation: "max"}]}]}}, want: 1, why: "run guard and requirement guard share id"},
  {doc: {spec: {guards: [{aggregation: "rate"}], requirements: [{name: "r", criteria: [{aggregation: "rate"}]}]}}, want: 0, why: "run guard and criterion share id"},
  {doc: {spec: {guards: [{aggregation: "rate"}], requirements: [{name: "r", guards: [{aggregation: "count"}], criteria: [{aggregation: "max"}]}]}}, want: 0, why: "unnamed run guard and unnamed guard differ by aggregation"},
  {doc: {spec: {guards: [{name: "reached", aggregation: "rate"}], requirements: [{name: "r", guards: [{name: "reached", aggregation: "count"}], criteria: [{aggregation: "max"}]}]}}, want: 1, why: "guard takes the name of a run guard"}
] as $probes
| if ($probes | length) < 11 then error("identity probe floor violated") else . end
| [$probes[] | . as $p | ($p.doc | doc_identity.errs | length) as $got | select($got != $p.want) | "\($p.why): got \($got), want \($p.want)"]
| .[]
' 2>&1)"; then
  bad "identity selftest jq failed: $id_selftest"
elif [ -n "$id_selftest" ]; then
  bad "identity selftest: $id_selftest"
else
  ok "identity selftest: 11 probes hold"
fi

if ! rp_selftest="$(jq -rn "$JQ_REPORT"'
def req($n; $o; $c; $g; $rsn): {name: $n, outcome: $o, criteria: $c} + (if $g then {guards: $g} else {} end) + (if $rsn then {reason: $rsn} else {} end);
def doc($o; $rs): {spec: {outcome: $o, requirements: $rs}};
[
  {d: doc("pass"; [req("r"; "pass"; [{predicateId: "p95", outcome: "pass"}]; null; null)]), ok: true, why: "all-pass"},
  {d: doc("pass"; [req("r"; "pass"; [{predicateId: "rate", outcome: "pass"}]; [{predicateId: "rate", outcome: "pass"}]; null)]), ok: true, why: "shared guard/criterion predicateId"},
  {d: doc("not-assertable"; [req("r"; "not-assertable"; [{predicateId: "p99", outcome: "not-assertable", reason: "guard-violated"}]; [{predicateId: "rate", outcome: "fail", reason: "threshold-not-met"}]; "guard-violated")]), ok: true, why: "violated guard valid"},
  {d: doc("fail"; [req("r"; "fail"; [{predicateId: "p95", outcome: "fail", paths: [{path: ["a"], outcome: "pass"}, {path: ["b"], outcome: "fail", reason: "threshold-not-met"}]}]; null; null)]), ok: true, why: "paths fail rollup"},
  {d: doc("not-assertable"; [req("r"; "not-assertable"; [{predicateId: "p95", outcome: "not-assertable", paths: [{path: ["a"], outcome: "pass"}, {path: ["b"], outcome: "not-assertable", reason: "no-data"}]}]; null; null)]), ok: true, why: "paths not-assertable rollup"},
  {d: doc("not-assertable"; [req("r"; "not-assertable"; [{predicateId: "p99", outcome: "not-assertable", reason: "no-data"}]; [{predicateId: "rate", outcome: "not-assertable", reason: "no-data"}]; null)]), ok: true, why: "not-assertable guard with not-assertable criterion"},
  {d: doc("fail"; [req("r"; "fail"; [{predicateId: "p99", outcome: "fail", reason: "threshold-not-met"}]; [{predicateId: "rate", outcome: "not-assertable", reason: "no-data"}]; null)]), ok: true, why: "not-assertable guard with fail criterion"},
  {d: doc("pass"; [req("dup"; "pass"; [{predicateId: "p95", outcome: "pass"}]; null; null), req("dup"; "pass"; [{predicateId: "p99", outcome: "pass"}]; null; null)]), ok: false, why: "duplicate requirement name"},
  {d: doc("pass"; [req("r"; "pass"; [{predicateId: "p95", outcome: "pass"}, {predicateId: "p95", outcome: "pass"}]; null; null)]), ok: false, why: "duplicate predicateId in criteria"},
  {d: doc("pass"; [req("r"; "pass"; [{predicateId: "p95", outcome: "pass"}]; [{predicateId: "rate", outcome: "pass"}, {predicateId: "rate", outcome: "pass"}]; null)]), ok: false, why: "duplicate predicateId in guards"},
  {d: doc("not-assertable"; [req("r"; "not-assertable"; [{predicateId: "p99", outcome: "pass"}]; [{predicateId: "rate", outcome: "fail", reason: "threshold-not-met"}]; "guard-violated")]), ok: false, why: "violated guard with pass criterion"},
  {d: doc("not-assertable"; [req("r"; "not-assertable"; [{predicateId: "p99", outcome: "not-assertable", reason: "no-data"}]; [{predicateId: "rate", outcome: "fail", reason: "threshold-not-met"}]; "guard-violated")]), ok: false, why: "violated guard with wrong criterion reason"},
  {d: doc("not-assertable"; [req("r"; "not-assertable"; [{predicateId: "p99", outcome: "not-assertable", reason: "guard-violated", paths: [{path: ["a"], outcome: "pass"}]}]; [{predicateId: "rate", outcome: "fail", reason: "threshold-not-met"}]; "guard-violated")]), ok: false, why: "violated guard with pass path"},
  {d: doc("not-assertable"; [req("r"; "not-assertable"; [{predicateId: "p99", outcome: "not-assertable", reason: "guard-violated", paths: [{path: ["a"], outcome: "not-assertable", reason: "no-data"}]}]; [{predicateId: "rate", outcome: "fail", reason: "threshold-not-met"}]; "guard-violated")]), ok: false, why: "violated guard with wrong path reason"},
  {d: doc("not-assertable"; [req("r"; "not-assertable"; [{predicateId: "p99", outcome: "not-assertable", reason: "guard-violated"}]; [{predicateId: "rate", outcome: "fail", reason: "threshold-not-met"}]; "no-data")]), ok: false, why: "violated guard with wrong req reason"},
  {d: doc("fail"; [req("r"; "fail"; [{predicateId: "p99", outcome: "not-assertable", reason: "guard-violated"}]; [{predicateId: "rate", outcome: "fail", reason: "threshold-not-met"}]; "guard-violated")]), ok: false, why: "violated guard with fail requirement"},
  {d: doc("not-assertable"; [req("r"; "not-assertable"; [{predicateId: "p99", outcome: "pass"}]; [{predicateId: "rate", outcome: "not-assertable", reason: "no-data"}]; null)]), ok: false, why: "not-assertable guard with pass criterion"},
  {d: doc("not-assertable"; [req("r"; "not-assertable"; [{predicateId: "p99", outcome: "not-assertable", reason: "no-data", paths: [{path: ["a"], outcome: "pass"}, {path: ["b"], outcome: "not-assertable", reason: "no-data"}]}]; [{predicateId: "rate", outcome: "not-assertable", reason: "no-data"}]; null)]), ok: false, why: "not-assertable guard with pass path"},
  {d: doc("pass"; [req("r"; "pass"; [{predicateId: "p95", outcome: "fail", reason: "threshold-not-met"}]; null; null)]), ok: false, why: "criteria rollup mismatch on requirement"},
  {d: doc("pass"; [req("r"; "pass"; [{predicateId: "p95", outcome: "pass", paths: [{path: ["a"], outcome: "pass"}, {path: ["b"], outcome: "fail", reason: "threshold-not-met"}]}]; null; null)]), ok: false, why: "paths rollup mismatch"},
  {d: doc("pass"; [req("r1"; "pass"; [{predicateId: "p95", outcome: "pass"}]; null; null), req("r2"; "not-assertable"; [{predicateId: "p95", outcome: "not-assertable", reason: "no-data"}]; null; null)]), ok: false, why: "spec.outcome rollup mismatch"}
] as $probes
| if ($probes | length) < 21 then error("report probe floor violated") else . end
| [$probes[] | . as $p | ($p.d | doc_report_errors) as $errs
    | select(($p.ok and ($errs | length) > 0) or (($p.ok | not) and ($errs | length) == 0))
    | "\($p.why): \($errs)"]
| .[]
' 2>&1)"; then
  bad "report selftest jq failed: $rp_selftest"
elif [ -n "$rp_selftest" ]; then
  bad "report selftest: $rp_selftest"
else
  ok "report selftest: 21 probes hold"
fi

if ! xdoc_selftest="$(jq -rn "$JQ_REPORT"'
{
  "suite-a": {requirements: ["whole-run", "checkout"], runGuards: []},
  "suite-b": {requirements: ["a", "b"], runGuards: ["rate"]},
  "suite-twice": {requirements: ["a"], runGuards: [], ambiguous: true}
} as $rs
| def run($value): {predicateId: "rate", outcome: "pass", actualValue: $value};
  def set_b($a; $b): {spec: {requirementSet: {name: "suite-b"}, requirements: [{name: "a", guards: $a}, {name: "b", guards: $b}]}};
  [
    {d: {spec: {requirementSet: {name: "suite-a"}, requirements: [{name: "checkout"}, {name: "whole-run"}]}}, ok: true, why: "matching requirement names"},
    {d: {spec: {requirementSet: {name: "suite-a"}, requirements: [{name: "whole-run"}, {name: "extra"}]}}, ok: false, why: "mismatched requirement names"},
    {d: {spec: {requirementSet: {name: "suite-twice"}, requirements: [{name: "a"}]}}, ok: false, why: "report of a name two sets carry"},
    {d: set_b([run(5)]; [run(5) + {displayName: "Rate"}]), ok: true, why: "run guard on every requirement"},
    {d: set_b([run(5)]; []), ok: false, why: "run guard missing from a requirement"},
    {d: set_b([run(5)]; [run(6)]), ok: false, why: "run guard with two results"},
    {d: set_b([run(5)]; [run(5) + {outcome: "fail", reason: "threshold-not-met"}]), ok: false, why: "run guard with two outcomes of one value"},
    {d: {spec: {requirementSet: {name: "suite-b"}, requirements: [{name: "a", guards: [run(5)]}, {name: "b"}]}}, ok: false, why: "requirement without any guard"},
    {d: set_b([{predicateId: "rate", outcome: "pass", paths: []}]; [{predicateId: "rate", outcome: "pass", paths: []}]), ok: false, why: "run guard reported per path"}
  ]
| if length < 9 then error("cross-doc probe floor violated") else . end
| [.[] | . as $p | ($p.d | cross_doc_errors($rs)) as $errs
    | select(($p.ok and ($errs | length) > 0) or (($p.ok | not) and ($errs | length) == 0))
    | "\($p.why): \($errs)"]
| .[]
' 2>&1)"; then
  bad "cross-doc selftest jq failed: $xdoc_selftest"
elif [ -n "$xdoc_selftest" ]; then
  bad "cross-doc selftest: $xdoc_selftest"
else
  ok "cross-doc selftest: 9 probes hold"
fi

if jq -rn "$JQ_REPORT"' [] | rollup_outcomes' >/dev/null 2>&1; then
  bad "rollup_outcomes accepted empty list"
elif jq -rn "$JQ_REPORT"' ["pass", "bogus"] | rollup_outcomes' >/dev/null 2>&1; then
  bad "rollup_outcomes accepted unknown outcome"
else
  ok "rollup_outcomes rejects empty and unknown outcomes"
fi

# ---------------------------------------------------------------------------
section "Examples validate against the schemas"
jv "$REQ_SCHEMA" >/dev/null || bad "$REQ_SCHEMA failed to compile"
jv "$REPORT_SCHEMA" >/dev/null || bad "$REPORT_SCHEMA failed to compile"

# index_reqset <index.json> <set-as-json> — adds the set to the index the cross-document checks read.
index_reqset() {
  local index="$1" doc="$2" updated=""
  if ! updated="$(jq --argjson doc "$doc" '.[$doc.metadata.name] = {requirements: [($doc.spec.requirements // [])[].name], runGuards: [($doc.spec.guards // [])[] | .name // .aggregation], ambiguous: has($doc.metadata.name)}' "$index" 2>&1)"; then
    printf '%s\n' "$updated"
    return 1
  fi
  printf '%s\n' "$updated" >"$index"
}

printf '{}' >"$tmp/reqsets.json"
for f in "${examples[@]}"; do
  if ! ex_json="$(yq -o=json "$f" 2>&1)"; then
    bad "$f: yq JSON conversion failed: $ex_json"
    continue
  fi
  if ! kind="$(printf '%s\n' "$ex_json" | jq -r '.kind // empty' 2>&1)"; then
    bad "$f: jq failed reading kind: $kind"
    continue
  fi
  if [ "$kind" = "RequirementSet" ]; then
    if ! indexed="$(index_reqset "$tmp/reqsets.json" "$ex_json")"; then
      bad "$f: jq failed indexing RequirementSet: $indexed"
      continue
    fi
  fi
done

identity_lists=0
report_docs=0
for f in "${examples[@]}"; do
  if ! ex_json="$(yq -o=json "$f" 2>&1)"; then
    bad "$f: yq JSON conversion failed: $ex_json"
    continue
  fi
  if ! kind="$(printf '%s\n' "$ex_json" | jq -r '.kind // empty' 2>&1)"; then
    bad "$f: jq failed reading kind: $kind"
    continue
  fi
  case "$kind" in
    RequirementSet)
      if jv -q "$REQ_SCHEMA" "$f"; then
        if ! id_out="$(printf '%s\n' "$ex_json" | jq -r "$JQ_IDENTITY"' doc_identity | "\(.lists)|\(.errs | join("; "))"' 2>&1)"; then
          bad "$f: identity jq failed: $id_out"
          continue
        fi
        cnt="${id_out%%|*}"
        errs="${id_out#*|}"
        identity_lists=$((identity_lists + cnt))
        if [ -n "$errs" ]; then
          bad "$f: $errs"
        else
          ok "$f [RequirementSet]"
        fi
      else
        bad "$f failed $REQ_SCHEMA"
      fi
      ;;
    EvaluationReport)
      if jv -q "$REPORT_SCHEMA" "$f"; then
        if ! rp_out="$(printf '%s\n' "$ex_json" | jq -r --slurpfile rs "$tmp/reqsets.json" "$JQ_REPORT"' (doc_report_errors + cross_doc_errors($rs[0])) | join("; ")' 2>&1)"; then
          bad "$f: report jq failed: $rp_out"
          continue
        fi
        report_docs=$((report_docs + 1))
        if [ -n "$rp_out" ]; then
          bad "$f: $rp_out"
        else
          ok "$f [EvaluationReport]"
        fi
      else
        bad "$f failed $REPORT_SCHEMA"
      fi
      ;;
    *)
      bad "$f: unsupported kind '$kind'"
      ;;
  esac
done
[ "$identity_lists" -ge 6 ] || bad "identity check read $identity_lists lists, expected >= 6"
[ "$report_docs" -ge 1 ] || bad "report check read $report_docs docs, expected >= 1"
section_ok "identity: $identity_lists lists read; report: $report_docs document(s) read"

# ---------------------------------------------------------------------------
section "Schemas validate their own examples, share defs, and still reject"
for def_name in op unit aggregation name displayName annotations; do
  if ! jq -en --slurpfile r "$REQ_SCHEMA" --slurpfile e "$REPORT_SCHEMA" --arg k "$def_name" \
    '($r[0]."$defs"[$k] | del(.description, .examples)) == ($e[0]."$defs"[$k] | del(.description, .examples))' >/dev/null 2>&1; then
    bad "\$defs/$def_name drifted between $REQ_SCHEMA and $REPORT_SCHEMA"
  fi
done
section_ok "6 shared \$defs match between RequirementSet and EvaluationReport"

root_id_lists=0
root_report_docs=0
embedded_examples=0
check_schema_examples() {
  local schema="$1" mode="$2"
  local rows="" i=0 row="" id_out="" rp_out=""

  if ! rows="$(jq -r '.examples[] | tojson | @base64' "$schema" 2>&1)"; then
    bad "$schema: jq failed reading root examples: $rows"
    return
  fi
  if [ -z "$rows" ]; then
    bad "$schema: missing root examples"
    return
  fi
  while IFS= read -r row; do
    [ -n "$row" ] || continue
    if ! printf '%s' "$row" | base64 --decode >"$tmp/root_ex_$i.json"; then
      bad "$schema root example $i: base64 decode failed"
      i=$((i + 1))
      continue
    fi
    if ! jv -q "$schema" "$tmp/root_ex_$i.json"; then
      bad "$schema root example $i failed validation"
    fi
    if [ "$mode" = "identity" ]; then
      if ! id_out="$(jq -r "$JQ_IDENTITY"' doc_identity | "\(.lists)|\(.errs | join("; "))"' "$tmp/root_ex_$i.json" 2>&1)"; then
        bad "$schema root example $i: identity jq failed: $id_out"
      else
        root_id_lists=$((root_id_lists + ${id_out%%|*}))
        [ -z "${id_out#*|}" ] || bad "$schema root example $i: ${id_out#*|}"
      fi
    else
      if ! rp_out="$(jq -r "$JQ_REPORT"' doc_report_errors | join("; ")' "$tmp/root_ex_$i.json" 2>&1)"; then
        bad "$schema root example $i: report jq failed: $rp_out"
      else
        root_report_docs=$((root_report_docs + 1))
        [ -z "$rp_out" ] || bad "$schema root example $i: $rp_out"
      fi
    fi
    i=$((i + 1))
  done <<<"$rows"

  # Collect every $defs entry and every inline object schema with properties.
  local nodes=""
  if ! nodes="$(jq -r '
    . as $root
    | def walk_nodes($node; $ptr):
        if ($node | type) != "object" then empty
        else
          (if $ptr != "" and ($node.properties? | type) == "object" then
             {ptr: $ptr, sub: $node}
           else empty end),
          (if ($node."$defs"? | type) == "object" then
             $node."$defs" | to_entries[] | {ptr: "\($ptr)/$defs/\(.key)", sub: .value}
           else empty end),
          (if ($node.properties? | type) == "object" then
             $node.properties | to_entries[] | walk_nodes(.value; "\($ptr)/properties/\(.key)")
           else empty end),
          (if ($node."$defs"? | type) == "object" then
             $node."$defs" | to_entries[] | walk_nodes(.value; "\($ptr)/$defs/\(.key)")
           else empty end),
          (if ($node.items? | type) == "object" then
             walk_nodes($node.items; "\($ptr)/items")
           else empty end),
          (if ($node.additionalProperties? | type) == "object" then
             walk_nodes($node.additionalProperties; "\($ptr)/additionalProperties")
           else empty end)
        end;
    [walk_nodes(.; "")] | unique_by(.ptr)[] | @base64
  ' "$schema" 2>&1)"; then
    bad "$schema: jq failed walking embedded schemas: $nodes"
    return
  fi

  local j=0 node_b64="" ptr="" ex_count="" ex_rows="" ex_b64="" k=0
  while IFS= read -r node_b64; do
    [ -n "$node_b64" ] || continue
    if ! printf '%s' "$node_b64" | base64 --decode >"$tmp/node_$j.json"; then
      bad "$schema embedded node $j: base64 decode failed"
      j=$((j + 1))
      continue
    fi
    ptr="$(jq -r '.ptr' "$tmp/node_$j.json")"
    ex_count="$(jq -r 'if (.sub.examples? | type) == "array" then (.sub.examples | length) else 0 end' "$tmp/node_$j.json")"
    if [ "$ex_count" -eq 0 ]; then
      bad "$schema $ptr: missing non-empty examples[]"
      j=$((j + 1))
      continue
    fi
    if ! jq --slurpfile r "$schema" '({"$schema": $r[0]."$schema", "$defs": $r[0]."$defs"} + (.sub | del(.examples)))' \
      "$tmp/node_$j.json" >"$tmp/sub_schema_$j.json" 2>"$tmp/jq.err"; then
      bad "$schema $ptr: jq failed building wrapper schema: $(cat "$tmp/jq.err")"
      j=$((j + 1))
      continue
    fi
    if ! ex_rows="$(jq -r '.sub.examples[] | tojson | @base64' "$tmp/node_$j.json" 2>&1)"; then
      bad "$schema $ptr: jq failed reading examples: $ex_rows"
      j=$((j + 1))
      continue
    fi
    k=0
    while IFS= read -r ex_b64; do
      [ -n "$ex_b64" ] || continue
      if ! printf '%s' "$ex_b64" | base64 --decode >"$tmp/sub_ex_${j}_${k}.json"; then
        bad "$schema $ptr example $k: base64 decode failed"
        k=$((k + 1))
        continue
      fi
      if ! jv -q "$tmp/sub_schema_$j.json" "$tmp/sub_ex_${j}_${k}.json" >/dev/null; then
        bad "$schema $ptr example $k failed validation"
      fi
      embedded_examples=$((embedded_examples + 1))
      k=$((k + 1))
    done <<<"$ex_rows"
    j=$((j + 1))
  done <<<"$nodes"
}

ex_fail_before="$fail"
check_schema_examples "$REQ_SCHEMA" "identity"
check_schema_examples "$REPORT_SCHEMA" "report"
[ "$root_id_lists" -ge 1 ] || bad "$REQ_SCHEMA root example identity check read 0 lists"
[ "$root_report_docs" -ge 1 ] || bad "$REPORT_SCHEMA root example report check read 0 docs"
[ "$embedded_examples" -ge 40 ] || bad "embedded schema example floor violated: $embedded_examples < 40"
if [ "$fail" -eq "$ex_fail_before" ]; then
  ok "schema examples valid (root identity lists=$root_id_lists, root report docs=$root_report_docs, embedded=$embedded_examples)"
fi

# Helpers for positive and negative closure probes.
expect_reject() { # schema, base_json, label, jq_filter
  local schema="$1" base="$2" label="$3" expr="$4"
  local jv_out=""
  if ! jq "$expr" "$base" >"$tmp/probe.json" 2>"$tmp/jq.err"; then
    bad "$schema probe '$label': jq failed: $(cat "$tmp/jq.err")"
    return
  fi
  if [ ! -s "$tmp/probe.json" ]; then
    bad "$schema probe '$label': empty probe JSON"
    return
  fi
  if jv_out="$(jv "$schema" "$tmp/probe.json" 2>&1)"; then
    bad "$schema accepts what it must reject: $label"
  elif ! printf '%s\n' "$jv_out" | grep -q "$JV_VALIDATION_RE"; then
    bad "$schema probe '$label' failed for non-validation reason: $jv_out"
  fi
}

expect_accept() { # base_json, schema, label, jq_filter
  local base="$1" schema="$2" label="$3" expr="$4"
  local jv_out=""
  if ! jq "$expr" "$base" >"$tmp/good.json" 2>"$tmp/jq.err"; then
    bad "$schema positive case '$label': jq failed: $(cat "$tmp/jq.err")"
    return
  fi
  if [ ! -s "$tmp/good.json" ]; then
    bad "$schema positive case '$label': empty probe JSON"
    return
  fi
  if ! jv_out="$(jv "$schema" "$tmp/good.json" 2>&1)"; then
    bad "$schema rejected valid case '$label': $jv_out"
  fi
}

# RequirementSet base doc + closure probes.
req_fail_before="$fail"
cat >"$tmp/req_base.json" <<'JSON'
{"apiVersion":"opennfr.io/v1","kind":"RequirementSet","metadata":{"name":"probe","displayName":"a probe","annotations":{"k":"v"}},"spec":{"requirements":[{"name":"r","selector":{},"guards":[{"aggregation":"rate","op":"gte","threshold":1,"unit":"{request}/s"}],"criteria":[{"metric":"m","aggregation":"max","op":"lte","threshold":1,"unit":"ms"}]}]}}
JSON
jv -q "$REQ_SCHEMA" "$tmp/req_base.json" || bad "RequirementSet probe base doc is invalid"

req_probes=0
req_reject() {
  req_probes=$((req_probes + 1))
  expect_reject "$REQ_SCHEMA" "$tmp/req_base.json" "$1" "$2"
}
req_reject "unknown field on root" '.displayName = "x"'
req_reject "unknown field on metadata" '.metadata.nope = "x"'
req_reject "unknown field on requirement" '.spec.requirements[0].nope = "x"'
req_reject "unknown field on criterion" '.spec.requirements[0].criteria[0].nope = "x"'
req_reject "unknown field on guard" '.spec.requirements[0].guards[0].nope = "x"'
req_reject "missing apiVersion" 'del(.apiVersion)'
req_reject "missing selector" 'del(.spec.requirements[0].selector)'
req_reject "missing criteria" 'del(.spec.requirements[0].criteria)'
req_reject "invalid apiVersion" '.apiVersion = "opennfr.io/v2"'
req_reject "invalid kind" '.kind = "Requirement"'
req_reject "invalid unit mss" '.spec.requirements[0].criteria[0].unit = "mss"'
req_reject "invalid op approx" '.spec.requirements[0].criteria[0].op = "approx"'
req_reject "invalid aggregation p999" '.spec.requirements[0].criteria[0].aggregation = "p999"'
req_reject "non-numeric threshold" '.spec.requirements[0].criteria[0].threshold = "500ms"'
req_reject "invalid name" '.metadata.name = "Bad Name!"'
req_reject "empty requirements" '.spec.requirements = []'
req_reject "empty criteria" '.spec.requirements[0].criteria = []'
req_reject "empty guards" '.spec.requirements[0].guards = []'
req_reject "scalar loadtest.group.name" '.spec.requirements[0].selector = {"loadtest.group.name": "Checkout"}'
req_reject "empty loadtest.group.name" '.spec.requirements[0].selector = {"loadtest.group.name": []}'
req_reject "metric and bad together" '.spec.requirements[0].criteria[0] += {bad: {"error.type": "*"}, aggregation: "rate", unit: "%"}'
req_reject "bad and good together" '.spec.requirements[0].criteria[0] |= (del(.metric) + {bad: {"error.type": "*"}, good: {"error.type": "*"}, aggregation: "rate", unit: "%"})'
req_reject "percentile over fraction" '.spec.requirements[0].criteria[0] |= (del(.metric) + {bad: {"error.type": "*"}, aggregation: "p95", unit: "%"})'
req_reject "spread without metric" 'del(.spec.requirements[0].criteria[0].metric)'

req_accepts=0
req_accept() {
  req_accepts=$((req_accepts + 1))
  expect_accept "$tmp/req_base.json" "$REQ_SCHEMA" "$1" "$2"
}
jq_shape='def of($sel; $c): .spec.requirements[0] = {name: "r", selector: $sel, criteria: [$c + {op: "lte", threshold: 1}]};
def group: {"loadtest.group.name": ["Checkout"]};
def quantified: group + {"loadtest.request.name": "*"};
def errors: {"error.type": "*"};
'
shape_reject() { req_reject "$1" "$jq_shape $2"; }
shape_accept() { req_accept "$1" "$jq_shape $2"; }

shape_reject "bad share in ms" 'of({}; {bad: errors, aggregation: "rate", unit: "ms"})'
shape_reject "good share in {request}/s" 'of({}; {good: errors, aggregation: "rate", unit: "{request}/s"})'
shape_reject "bad count in %" 'of({}; {bad: errors, aggregation: "count", unit: "%"})'
shape_reject "request rate in By" 'of({}; {aggregation: "rate", unit: "By"})'
shape_reject "request rate in {vu}" 'of({}; {aggregation: "rate", unit: "{vu}"})'
shape_reject "request count in {iteration}" 'of({}; {aggregation: "count", unit: "{iteration}"})'
shape_reject "request rate in {iteration}/s" 'of({}; {aggregation: "rate", unit: "{iteration}/s"})'
shape_reject "quantified request count in {iteration}" 'of(quantified; {aggregation: "count", unit: "{iteration}"})'
shape_reject "traversal count in {request}" 'of(group; {aggregation: "count", unit: "{request}"})'
shape_reject "traversal rate in {request}/s" 'of(group; {aggregation: "rate", unit: "{request}/s"})'
shape_reject "traversal bad count in %" 'of(group; {bad: errors, aggregation: "count", unit: "%"})'
shape_reject "traversal good count in {request}/s" 'of(group; {good: errors, aggregation: "count", unit: "{request}/s"})'
shape_reject "guard rate in ms" '.spec.requirements[0].guards[0].unit = "ms"'
shape_reject "traversal guard in {request}/s" '.spec.requirements[0].selector = group | .spec.requirements[0].guards[0].unit = "{request}/s"'

shape_accept "bad share in 1" 'of({}; {bad: errors, aggregation: "rate", unit: "1"})'
shape_accept "good share in %" 'of({}; {good: errors, aggregation: "rate", unit: "%"})'
shape_accept "bad count in {request}" 'of({}; {bad: errors, aggregation: "count", unit: "{request}"})'
shape_accept "request count in {request}" 'of({}; {aggregation: "count", unit: "{request}"})'
shape_accept "request rate in {request}/s" 'of({}; {aggregation: "rate", unit: "{request}/s"})'
shape_accept "quantified request count in {request}" 'of(quantified; {aggregation: "count", unit: "{request}"})'
shape_accept "traversal count in {iteration}" 'of(group; {aggregation: "count", unit: "{iteration}"})'
shape_accept "traversal rate in {iteration}/s" 'of(group; {aggregation: "rate", unit: "{iteration}/s"})'
shape_accept "traversal bad count in {iteration}" 'of(group; {bad: errors, aggregation: "count", unit: "{iteration}"})'
shape_accept "traversal bad count in {request}" 'of(group; {bad: errors, aggregation: "count", unit: "{request}"})'
shape_accept "traversal guard in {iteration}/s" '.spec.requirements[0].selector = group | .spec.requirements[0].guards[0].unit = "{iteration}/s"'
shape_accept "traversal bad share in %" 'of(group; {bad: errors, aggregation: "rate", unit: "%"})'
shape_accept "metric count in any unit" 'of({}; {metric: "m", aggregation: "count", unit: "1"})'
shape_accept "metric rate in any unit" 'of({}; {metric: "m", aggregation: "rate", unit: "1"})'
shape_accept "traversal metric count in any unit" 'of(group; {metric: "m", aggregation: "count", unit: "1"})'
shape_accept "traversal metric rate in any unit" 'of(group; {metric: "m", aggregation: "rate", unit: "1"})'
shape_accept "traversal good share in %" 'of(group; {good: errors, aggregation: "rate", unit: "%"})'
shape_accept "traversal good count in {request}" 'of(group; {good: errors, aggregation: "count", unit: "{request}"})'

shape_reject "bad naming a request" 'of({}; {bad: {"loadtest.request.name": "a"}, aggregation: "rate", unit: "%"})'
shape_reject "bad naming every request" 'of({}; {bad: {"loadtest.request.name": "*"}, aggregation: "rate", unit: "%"})'
shape_reject "bad naming a group" 'of({}; {bad: {"loadtest.group.name": ["Checkout"]}, aggregation: "rate", unit: "%"})'
shape_reject "good naming a request" 'of({}; {good: {"loadtest.request.name": "a"}, aggregation: "rate", unit: "%"})'
shape_reject "good naming a group" 'of({}; {good: {"loadtest.group.name": ["Checkout"]}, aggregation: "rate", unit: "%"})'
shape_accept "bad narrowing by an attribute" 'of({}; {bad: {"http.route": "/a"}, aggregation: "rate", unit: "%"})'

shape_reject "bad with a null value" 'of({}; {bad: {"error.type": null}, aggregation: "rate", unit: "%"})'
shape_reject "good with a list value" 'of({}; {good: {"error.type": ["a"]}, aggregation: "rate", unit: "%"})'
shape_reject "bad that is not a map" 'of({}; {bad: "error.type", aggregation: "rate", unit: "%"})'
shape_reject "good that is not a map" 'of({}; {good: true, aggregation: "rate", unit: "%"})'

run_guard='.spec.guards = [{aggregation: "rate", op: "gte", threshold: 1000, unit: "{request}/s"}]'
req_accept "run guard beside an endpoint requirement" "$run_guard"' | .spec.requirements = [{name: "checkout", selector: {"loadtest.request.name": "POST /checkout"}, criteria: [{metric: "loadtest.request.duration", aggregation: "p99", op: "lte", threshold: 500, unit: "ms"}]}]'
req_accept "run guard beside a group requirement" "$run_guard"' | .spec.requirements[0] = {name: "r", selector: {"loadtest.group.name": ["Checkout"]}, criteria: [{aggregation: "count", op: "gte", threshold: 1, unit: "{iteration}"}]}'
req_reject "empty run guards" '.spec.guards = []'
req_reject "run guards not a list" '.spec.guards = {aggregation: "rate"}'
req_reject "unknown field on a run guard" "$run_guard"' | .spec.guards[0].nope = "x"'
req_reject "selector on a run guard" "$run_guard"' | .spec.guards[0].selector = {}'
req_reject "run guard rate in ms" "$run_guard"' | .spec.guards[0].unit = "ms"'
req_reject "run guard rate in {iteration}/s" "$run_guard"' | .spec.guards[0].unit = "{iteration}/s"'
req_reject "run guard percentile without metric" "$run_guard"' | .spec.guards[0].aggregation = "p99"'
req_reject "run guards without requirements" "$run_guard"' | del(.spec.requirements)'
req_accept "run guard count in {request}" "$run_guard"' | .spec.guards[0] |= (.aggregation = "count" | .unit = "{request}")'
req_reject "run guard count in {iteration}" "$run_guard"' | .spec.guards[0] |= (.aggregation = "count" | .unit = "{iteration}")'

[ "$req_probes" -ge 56 ] || bad "RequirementSet closure probe floor violated: $req_probes < 56"
[ "$req_accepts" -ge 22 ] || bad "RequirementSet accept probe floor violated: $req_accepts < 22"

# Confirm jv reports the documented message for p95 over a fraction.
if ! jq '.spec.requirements[0].criteria[0] |= (del(.metric) + {bad: {"error.type": "*"}, aggregation: "p95", unit: "%"})' "$tmp/req_base.json" >"$tmp/p95.json" 2>"$tmp/jq.err"; then
  bad "RequirementSet p95 diagnostic jq failed: $(cat "$tmp/jq.err")"
else
  p95_out="$(jv "$REQ_SCHEMA" "$tmp/p95.json" 2>&1 || true)"
  if ! printf '%s\n' "$p95_out" | grep -q "value must be one of 'rate', 'count'"; then
    bad "RequirementSet diagnostic for p95 over fraction changed: $p95_out"
  fi
fi
if [ "$fail" -eq "$req_fail_before" ]; then
  ok "RequirementSet: $req_probes closures still reject"
fi

# EvaluationReport base doc + positive checks + closure probes.
rep_fail_before="$fail"
cat >"$tmp/rep_base.json" <<'JSON'
{"apiVersion":"opennfr.io/v1","kind":"EvaluationReport","metadata":{"name":"probe-report","displayName":"Probe","annotations":{"k":"v"}},"spec":{"requirementSet":{"name":"checkout-release-soak"},"run":{"attributes":{"service.name":"checkout","deployment.environment.name":"staging"}},"evaluator":{"name":"example-evaluator","version":"1.0.0","percentileMethod":"hdrhistogram","relativeError":0.001},"outcome":"fail","requirements":[{"name":"whole-run","outcome":"not-assertable","reason":"guard-violated","guards":[{"predicateId":"rate","op":"gte","threshold":200,"unit":"{request}/s","actualValue":5,"outcome":"fail","reason":"threshold-not-met"}],"criteria":[{"predicateId":"p99","op":"lte","threshold":1000,"unit":"ms","actualValue":120,"outcome":"not-assertable","reason":"guard-violated"}]},{"name":"every-request","outcome":"fail","reason":"threshold-not-met","criteria":[{"predicateId":"p95","op":"lte","threshold":500,"unit":"ms","outcome":"fail","reason":"threshold-not-met","paths":[{"path":["Checkout","POST /checkout"],"actualValue":640,"outcome":"fail","reason":"threshold-not-met"},{"path":["GET /health"],"actualValue":45,"outcome":"pass"}]}]}]}}
JSON
jv -q "$REPORT_SCHEMA" "$tmp/rep_base.json" || bad "EvaluationReport probe base doc is invalid"

rep_accept() {
  expect_accept "$tmp/rep_base.json" "$REPORT_SCHEMA" "$1" "$2"
}
rep_accept "open annotations" '.metadata.annotations["example.org/owner"] = "perf"'
rep_accept "open run.attributes" '.spec.run.attributes["service.version"] = "1.2.3"'
rep_accept "spec without run" 'del(.spec.run)'
rep_accept "evaluator without optional fields" 'del(.spec.evaluator.percentileMethod, .spec.evaluator.relativeError)'
rep_accept "named predicateId" '.spec.requirements[0].guards[0].predicateId = "reached-target-rate"'
rep_accept "dotted predicateId" '.spec.requirements[0].criteria[0].predicateId = "p99.9"'
rep_accept "not-assertable predicate without actualValue" 'del(.spec.requirements[0].criteria[0].actualValue)'
rep_accept "not-assertable pathResult without actualValue" '.spec.requirements[1].criteria[0].paths += [{"path": ["POST /cart"], "outcome": "not-assertable", "reason": "no-data"}]'

rep_probes=0
rep_reject() {
  rep_probes=$((rep_probes + 1))
  expect_reject "$REPORT_SCHEMA" "$tmp/rep_base.json" "$1" "$2"
}
rep_reject "unknown field on root" '.nope = "x"'
rep_reject "unknown field on metadata" '.metadata.nope = "x"'
rep_reject "unknown field on spec" '.spec.nope = "x"'
rep_reject "unknown field on requirementSet" '.spec.requirementSet.nope = "x"'
rep_reject "unknown field on run" '.spec.run.nope = "x"'
rep_reject "unknown field on evaluator" '.spec.evaluator.nope = "x"'
rep_reject "unknown field on requirementResult" '.spec.requirements[0].nope = "x"'
rep_reject "unknown field on predicateResult" '.spec.requirements[0].criteria[0].nope = "x"'
rep_reject "unknown field on pathResult" '.spec.requirements[1].criteria[0].paths[0].nope = "x"'
rep_reject "missing evaluator" 'del(.spec.evaluator)'
rep_reject "missing evaluator.name" 'del(.spec.evaluator.name)'
rep_reject "missing evaluator.version" 'del(.spec.evaluator.version)'
rep_reject "missing requirementSet" 'del(.spec.requirementSet)'
rep_reject "missing spec.outcome" 'del(.spec.outcome)'
rep_reject "invalid outcome inconclusive" '.spec.outcome = "inconclusive"'
rep_reject "invalid reason threshold-exceeded" '.spec.requirements[0].reason = "threshold-exceeded"'
rep_reject "invalid percentileMethod" '.spec.evaluator.percentileMethod = "magic"'
rep_reject "negative relativeError" '.spec.evaluator.relativeError = -0.01'
rep_reject "relativeError above 1" '.spec.evaluator.relativeError = 1.5'
rep_reject "relativeError overflows float64" '.spec.evaluator.relativeError = 1e309'
rep_reject "invalid predicateId" '.spec.requirements[0].criteria[0].predicateId = "Bad Id!"'
rep_reject "empty run.attributes" '.spec.run.attributes = {}'
rep_reject "non-primitive run attribute" '.spec.run.attributes = {"bad": ["a"]}'
rep_reject "empty paths" '.spec.requirements[1].criteria[0].paths = []'
rep_reject "empty path" '.spec.requirements[1].criteria[0].paths[0].path = []'
rep_reject "reason on pass pathResult" '.spec.requirements[1].criteria[0].paths[1].reason = "no-data"'
rep_reject "reason on pass predicateResult" '.spec.requirements[1].criteria[0] |= (. + {outcome: "pass", reason: "no-data"})'
rep_reject "reason on pass requirementResult" '.spec.requirements[1] |= (. + {outcome: "pass", reason: "no-data"})'
rep_reject "fail predicate without reason" 'del(.spec.requirements[0].guards[0].reason)'
rep_reject "fail pathResult without reason" 'del(.spec.requirements[1].criteria[0].paths[0].reason)'
rep_reject "fail predicate wrong reason" '.spec.requirements[0].guards[0].reason = "no-data"'
rep_reject "not-assertable predicate without reason" 'del(.spec.requirements[0].criteria[0].reason)'
rep_reject "not-assertable predicate wrong reason" '.spec.requirements[0].criteria[0].reason = "threshold-not-met"'
rep_reject "not-assertable requirement wrong reason" '.spec.requirements[0].reason = "threshold-not-met"'
rep_reject "both actualValue and paths" '.spec.requirements[1].criteria[0].actualValue = 500'
rep_reject "fail predicate without actualValue or paths" 'del(.spec.requirements[0].guards[0].actualValue)'
rep_reject "pass pathResult without actualValue" 'del(.spec.requirements[1].criteria[0].paths[1].actualValue)'
rep_reject "fail pathResult without actualValue" 'del(.spec.requirements[1].criteria[0].paths[0].actualValue)'
[ "$rep_probes" -ge 38 ] || bad "EvaluationReport closure probe floor violated: $rep_probes < 38"
if [ "$fail" -eq "$rep_fail_before" ]; then
  ok "EvaluationReport: 8 positive cases accepted, $rep_probes closures still reject"
fi

# ---------------------------------------------------------------------------
section "Conformance cases are accepted and rejected as their folder says"

# document_problem <file> <kind> <sets-index.json> — prints why the gate rejects the document, nothing when it
# accepts it. It applies to a document what the sections above apply to the examples.
document_problem() {
  local f="$1" kind="$2" sets="$3"
  local why="" json="" got="" schema="" errs=""
  if ! why="$(check_yaml_json_invariants "$f")"; then
    printf '%s' "$why"
    return
  fi
  if ! json="$(yq -o=json "$f" 2>/dev/null)"; then
    printf 'yq JSON conversion failed'
    return
  fi
  got="$(printf '%s\n' "$json" | jq -r '.kind // empty')"
  if [ "$got" != "$kind" ]; then
    printf 'kind is %s, not %s' "$got" "$kind"
    return
  fi
  if [ "$kind" = "RequirementSet" ]; then schema="$REQ_SCHEMA"; else schema="$REPORT_SCHEMA"; fi
  if ! jv -q "$schema" "$f" >/dev/null 2>&1; then
    printf 'fails %s' "$schema"
    return
  fi
  if [ "$kind" = "RequirementSet" ]; then
    errs="$(printf '%s\n' "$json" | jq -r "$JQ_IDENTITY"' doc_identity.errs | join("; ")')" || errs="identity jq failed"
  else
    errs="$(printf '%s\n' "$json" | jq -r --slurpfile rs "$sets" "$JQ_REPORT"' (doc_report_errors + cross_doc_errors($rs[0])) | join("; ")')" || errs="report jq failed"
  fi
  printf '%s' "$errs"
}

# pair_problem <case-dir> — prints why the gate rejects the pair, nothing when it accepts it.
pair_problem() {
  local dir="$1"
  local why="" json=""
  why="$(document_problem "$dir/set.yaml" RequirementSet "$tmp/no-sets.json")"
  if [ -n "$why" ]; then
    printf 'set.yaml: %s' "$why"
    return
  fi
  printf '{}' >"$tmp/pair-sets.json"
  json="$(yq -o=json "$dir/set.yaml")"
  if ! why="$(index_reqset "$tmp/pair-sets.json" "$json")"; then
    printf 'set.yaml: %s' "$why"
    return
  fi
  why="$(document_problem "$dir/report.yaml" EvaluationReport "$tmp/pair-sets.json")"
  if [ -z "$why" ] && [ "$(yq '.spec.requirementSet.name' "$dir/report.yaml")" != "$(yq '.metadata.name' "$dir/set.yaml")" ]; then
    why="report names another requirement set"
  fi
  printf '%s' "$why"
}

# judge <verdict> <label> <problem>
judge() {
  local verdict="$1" label="$2" problem="$3"
  conf_cases=$((conf_cases + 1))
  if [ "$verdict" = "valid" ] && [ -n "$problem" ]; then
    bad "$label must be accepted: $problem"
  elif [ "$verdict" = "invalid" ] && [ -z "$problem" ]; then
    bad "$label must be rejected"
  fi
}

printf '{}' >"$tmp/no-sets.json"
conf_cases=0
for verdict in valid invalid; do
  for pair in "RequirementSet:requirementset" "EvaluationReport:evaluationreport"; do
    kind="${pair%%:*}"
    dir="conformance/${pair#*:}/$verdict"
    seen=0
    for f in "$dir"/*.yaml "$dir"/*.json; do
      case "$f" in *.errors.json) continue ;; esac
      [ -f "$f" ] || continue
      seen=$((seen + 1))
      judge "$verdict" "$f" "$(document_problem "$f" "$kind" "$tmp/no-sets.json")"
    done
    [ "$seen" -gt 0 ] || bad "$dir holds no case"
  done
  seen=0
  for dir in conformance/pair/"$verdict"/*/; do
    [ -d "$dir" ] || continue
    seen=$((seen + 1))
    judge "$verdict" "${dir%/}" "$(pair_problem "${dir%/}")"
  done
  [ "$seen" -gt 0 ] || bad "conformance/pair/$verdict holds no case"
done
section_ok "$conf_cases conformance case(s) judged as their folder says"

# ---------------------------------------------------------------------------
section "Published docs tables are well-formed GFM"
check_gfm_tables() {
  awk '
  function cell_count(line,    s, i, n, ch, bs, open, j, rlen, cols, in_tick) {
    s = line
    sub(/^[ \t]+/, "", s)
    sub(/[ \t]+$/, "", s)
    sub(/^\|/, "", s)
    # Remove trailing unescaped pipe if present.
    n = length(s)
    if (n > 0 && substr(s, n, 1) == "|") {
      bs = 0
      for (k = n - 1; k >= 1 && substr(s, k, 1) == "\\"; k--) bs++
      if (bs % 2 == 0) s = substr(s, 1, n - 1)
    }
    cols = 1; i = 1; n = length(s)
    while (i <= n) {
      ch = substr(s, i, 1)
      if (ch == "\\") { i += 2; continue }
      if (ch == "`") {
        open = 0
        while (i + open <= n && substr(s, i + open, 1) == "`") open++
        j = i + open
        while (j <= n) {
          if (substr(s, j, 1) == "`") {
            rlen = 0
            while (j + rlen <= n && substr(s, j + rlen, 1) == "`") rlen++
            if (rlen == open) { i = j + rlen; break }
            j += rlen
          } else {
            j++
          }
        }
        if (j > n) i += open
        continue
      }
      if (ch == "|") cols++
      i++
    }
    return cols
  }
  function is_delim(line) {
    return (line ~ /^[ \t]*\|?([ \t]*:?-+:?[ \t]*\|)+([ \t]*:?-+:?[ \t]*\|?)?[ \t]*$/)
  }
  BEGIN { fence = ""; fence_len = 0; in_table = 0; tables = 0; errs = 0; prev = ""; prev_nr = 0 }
  {
    if (fence == "") {
      if ($0 ~ /^[ ]{0,3}(`{3,}|~{3,})/) {
        match($0, /(`{3,}|~{3,})/)
        fc = substr($0, RSTART, 1)
        flen = RLENGTH
        rest = substr($0, RSTART + RLENGTH)
        if (fc != "`" || index(rest, "`") == 0) {
          fence = fc; fence_len = flen
          in_table = 0; prev = ""
          next
        }
      }
      if (in_table) {
        if ($0 ~ /\|/) {
          cc = cell_count($0)
          if (cc != header_cols) {
            printf "line %d: table row has %d cells, expected %d\n", NR, cc, header_cols
            errs++
          }
        } else {
          in_table = 0
        }
        prev = $0; prev_nr = NR
        next
      }
      if (prev ~ /\|/ && is_delim($0)) {
        header_cols = cell_count(prev)
        delim_cols = cell_count($0)
        tables++
        if (delim_cols != header_cols) {
          printf "line %d: delimiter row has %d cells, header on line %d has %d\n", NR, delim_cols, prev_nr, header_cols
          errs++
        }
        in_table = 1
      }
      prev = $0; prev_nr = NR
    } else if ($0 ~ ("^[ ]{0,3}" fence "{" fence_len ",}[ \t]*$")) {
      fence = ""; fence_len = 0
    }
  }
  END {
    printf "TABLES=%d ERRS=%d\n", tables, errs
    exit (errs > 0 ? 1 : 0)
  }' "$1"
}

printf '| a | b |\n|---|---|\n| 1 | `x|y` |\n' >"$tmp/tbl_good.md"
if ! gfm_good="$(check_gfm_tables "$tmp/tbl_good.md")" || ! printf '%s\n' "$gfm_good" | grep -q 'TABLES=1 ERRS=0'; then
  bad "GFM table selftest failed on valid table: $gfm_good"
fi
printf '| a | b |\n|---|---|\n| 1 |\n' >"$tmp/tbl_bad.md"
if check_gfm_tables "$tmp/tbl_bad.md" >/dev/null 2>&1; then
  bad "GFM table selftest accepted mismatched row"
fi
printf '| a | b |\n|---|\n| 1 | 2 |\n' >"$tmp/tbl_delim_bad.md"
if check_gfm_tables "$tmp/tbl_delim_bad.md" >/dev/null 2>&1; then
  bad "GFM table selftest accepted mismatched delimiter"
fi

git ls-files -z --cached --others --exclude-standard >"$tmp/all_files.z"
total_tables=0
gfm_files=0
while IFS= read -r -d '' f; do
  case "$f" in
    README.md | docs/*.md) ;;
    *) continue ;;
  esac
  [ -f "$f" ] || continue
  gfm_files=$((gfm_files + 1))
  if ! gfm_out="$(check_gfm_tables "$f" 2>&1)"; then
    bad "$f GFM tables malformed: $gfm_out"
  else
    tbl_count="$(printf '%s\n' "$gfm_out" | awk -F'[= ]' '/^TABLES=/ { print $2 }')"
    total_tables=$((total_tables + ${tbl_count:-0}))
  fi
done <"$tmp/all_files.z"
if [ "$gfm_files" -eq 0 ]; then
  bad "no published documentation files scanned for GFM tables"
elif [ "$total_tables" -lt 15 ]; then
  bad "published docs: scanned $total_tables GFM tables across $gfm_files file(s), expected >= 15"
fi
section_ok "GFM tables: $total_tables well-formed table(s) across $gfm_files file(s)"

# ---------------------------------------------------------------------------
section "ideas/ is isolated"
stray_ideas="$(tr '\0' '\n' <"$tmp/all_files.z" | awk '/^ideas\// && !/\.md$/ { print }')"
if [ -n "$stray_ideas" ]; then
  bad "non-markdown file(s) under ideas/: $stray_ideas"
fi

if [ -f ideas/ideas.md ]; then
  entries="$(awk '/^\*\*/ { n++ } END { print n+0 }' ideas/ideas.md)"
  needs="$(awk '{ c += gsub(/\*Would need\*/, "") } END { print c+0 }' ideas/ideas.md)"
  if [ "$entries" -eq 0 ]; then
    bad "ideas/ideas.md: no idea entries found"
  elif [ "$entries" -ne "$needs" ]; then
    bad "ideas/ideas.md: $entries ideas, $needs say *Would need* (Principle VIII)"
  fi
fi

# Extract inline markdown link targets and reference link definitions outside code fences/spans.
extract_links() {
  awk '
  function mask_inline(s,    out, i, n, ch, open, j, rlen) {
    out = ""; n = length(s); i = 1
    while (i <= n) {
      ch = substr(s, i, 1)
      if (ch == "\\") {
        out = out substr(s, i, 2)
        i += 2
      } else if (ch == "`") {
        open = 0
        while (i + open <= n && substr(s, i + open, 1) == "`") open++
        j = i + open
        while (j <= n) {
          if (substr(s, j, 1) == "`") {
            rlen = 0
            while (j + rlen <= n && substr(s, j + rlen, 1) == "`") rlen++
            if (rlen == open) {
              i = j + rlen
              out = out " "
              break
            }
            j += rlen
          } else {
            j++
          }
        }
        if (j > n) { out = out substr(s, i, open); i += open }
      } else {
        out = out ch; i++
      }
    }
    return out
  }
  function emit_target(t) {
    sub(/^[ \t]+/, "", t)
    sub(/[ \t].*$/, "", t)
    gsub(/^<|>$/, "", t)
    if (t != "" && t !~ /^([Hh][Tt][Tt][Pp][Ss]?|[Mm][Aa][Ii][Ll][Tt][Oo]):/) print t
  }
  BEGIN { fence = ""; fence_len = 0 }
  {
    if (fence == "") {
      if ($0 ~ /^[ ]{0,3}(`{3,}|~{3,})/) {
        match($0, /(`{3,}|~{3,})/)
        fc = substr($0, RSTART, 1)
        flen = RLENGTH
        rest = substr($0, RSTART + RLENGTH)
        if (fc != "`" || index(rest, "`") == 0) {
          fence = fc; fence_len = flen
          next
        }
      }
      line = mask_inline($0)
      if (match(line, /^[ ]{0,3}\[[^\]]+\]:[ \t]*<?[^ \t>]+>?/)) {
        def = substr(line, RSTART, RLENGTH)
        sub(/^[ ]{0,3}\[[^\]]+\]:[ \t]*/, "", def)
        emit_target(def)
      }
      while (match(line, /\]\([^)\n]+\)/)) {
        t = substr(line, RSTART + 2, RLENGTH - 3)
        emit_target(t)
        line = substr(line, RSTART + RLENGTH)
      }
    } else if ($0 ~ ("^[ ]{0,3}" fence "{" fence_len ",}[ \t]*$")) {
      fence = ""; fence_len = 0
    }
  }' "$1"
}

cat >"$tmp/link_selftest.md" <<'MD'
[a](x.md)
`[b](y.md)`
```yaml
[c](z.md)
```
[u](https://example.com)
\`[e](ideas/e.md)\`
```yaml``` [f](ideas/f.md)
`a `` b` [h](ideas/h.md)
[ref]: ideas/r.md
MD
got_links="$(extract_links "$tmp/link_selftest.md" | tr '\n' ' ')"
want_links="x.md ideas/e.md ideas/f.md ideas/h.md ideas/r.md "
if [ "$got_links" != "$want_links" ]; then
  bad "link extractor selftest failed: got '$got_links', want '$want_links'"
fi

scanned_links=0
root_dir="$(pwd)"
while IFS= read -r -d '' f; do
  case "$f" in
    *.md) ;;
    *) continue ;;
  esac
  # Principle VIII: only specs/ is exempt from the ideas/ isolation check.
  case "$f" in
    specs/*) continue ;;
  esac
  [ -f "$f" ] || continue
  base_dir="$(dirname "$f")"
  check_exists=1
  case "$f" in
    .specify/* | .claude/* | .agents/*) check_exists=0 ;;
  esac
  while IFS= read -r target; do
    [ -n "$target" ] || continue
    path_only="${target%%#*}"
    [ -n "$path_only" ] || continue
    case "$path_only" in
      *\<* | *\>* | *\{*) continue ;;
    esac
    scanned_links=$((scanned_links + 1))
    if [[ "$path_only" == /* ]]; then
      resolved="$root_dir/${path_only#/}"
    else
      resolved="$root_dir/$base_dir/$path_only"
    fi
    if [ "$check_exists" -eq 1 ] && [ ! -e "$resolved" ]; then
      bad "$f -> $target (missing)"
    fi
    case "$f" in
      ideas/*) ;;
      *)
        canon="$(cd "$(dirname "$resolved")" 2>/dev/null && printf '%s/%s' "$(pwd)" "$(basename "$resolved")" || printf '%s' "$resolved")"
        case "$canon" in
          "$root_dir/ideas" | "$root_dir/ideas/"*)
            bad "$f links into ideas/ -> $target"
            ;;
        esac
        ;;
    esac
  done < <(extract_links "$f")
done <"$tmp/all_files.z"
[ "$scanned_links" -gt 0 ] || bad "no markdown links scanned"
section_ok "ideas/ is markdown-only, ideas balanced, and $scanned_links links checked (none into ideas/)"

# ---------------------------------------------------------------------------
section "Selector examples match the selector rule"
REFERENCE="docs/reference/requirement-set.md"
RULE_PHRASE="empty hierarchy"

JQ_SELECTOR='
def traversal_selector: has("loadtest.group.name") and (has("loadtest.request.name") | not);
def names_request: has("loadtest.request.name") and .["loadtest.request.name"] != "*";
def quantified: [.[] | if type == "array" then .[] else . end] | any(. == "*");
def value_matches($want): . != null and ($want == "*" or . == $want);
def hierarchy_matches($want):
  . as $have
  | $have != null and ($have | length) == ($want | length)
    and ([range($want | length)] | all($want[.] == "*" or $want[.] == $have[.]));
def matches($selector):
  . as $attributes
  | ($selector | to_entries | all(
      .key as $key | .value as $want | $attributes[$key]
      | if $key == "loadtest.group.name" then hierarchy_matches($want) else value_matches($want) end))
    and (($selector | names_request and (has("loadtest.group.name") | not) | not)
         or ($attributes | has("loadtest.group.name") | not));
def selected($selector):
  map(select(.record == (if $selector | traversal_selector then "traversal" else "request" end)
             and (.attributes | matches($selector))));
def evaluate($selector; $numerator):
  selected($selector) as $chosen
  | {picks: ([$chosen[] | select($numerator == null or (.attributes | matches($numerator))) | .id]
             | if length == 0 then "none" else join(" ") end),
     statements: (if $selector | quantified
                  then [$chosen[] | [.attributes["loadtest.group.name"], .attributes["loadtest.request.name"]]] | unique | length
                  else 1 end)};
'

# Prints the data rows of the GFM table under a marker line, its cells separated by \037.
table_rows() { # file, marker
  awk -v marker="$2" '
    $0 == marker { found = 1; next }
    found && /^[ \t]*$/ {
      if (rows > 0) exit
      next
    }
    found {
      if (++rows > 2) {
        line = $0
        sub(/^[ \t]*\|/, "", line)
        sub(/\|[ \t]*$/, "", line)
        gsub(/`/, "", line)
        gsub(/[ \t]*\|[ \t]*/, "\037", line)
        sub(/^[ \t]+/, "", line)
        sub(/[ \t]+$/, "", line)
        print line
      }
    }
  ' "$1"
}

flow_json() { # yaml
  printf '%s\n' "$1" | yq -o=json -I=0 2>/dev/null
}

example_doc() { # selector_json, criterion_json
  jq -n --argjson selector "$1" --argjson criterion "$2" \
    '{apiVersion: "opennfr.io/v1", kind: "RequirementSet", metadata: {name: "probe"},
      spec: {requirements: [{name: "r", selector: $selector, criteria: [$criterion]}]}}' >"$tmp/example.json"
}

sel_fail_before="$fail"
plain_criterion='{"metric":"m","aggregation":"max","op":"lte","threshold":1,"unit":"ms"}'
for marker in '<!-- selector-run -->' '<!-- selector-examples -->'; do
  if [ ! -f "$REFERENCE" ] || [ -z "$(table_rows "$REFERENCE" "$marker")" ]; then
    bad "selector examples: $REFERENCE has no table marked $marker"
  fi
done

run_json='[]'
run_rows=0
if [ -f "$REFERENCE" ]; then
  while IFS=$'\037' read -r id record attributes; do
    if [ -z "$id" ]; then
      bad "selector run: a record has no id"
      continue
    fi
    case "$record" in
      request | traversal) ;;
      *) bad "selector run record $id: unknown kind '$record'" ;;
    esac
    if ! attributes_json="$(flow_json "$attributes")" ||
      ! next="$(jq -c --arg id "$id" --arg record "$record" --argjson attributes "$attributes_json" \
        'if any(.[]; .id == $id) then error("duplicate id") else . + [{id: $id, record: $record, attributes: $attributes}] end' <<<"$run_json" 2>"$tmp/jq.err")"; then
      bad "selector run record $id: unreadable or repeated"
      continue
    fi
    run_json="$next"
    run_rows=$((run_rows + 1))
  done < <(table_rows "$REFERENCE" '<!-- selector-run -->')
fi

example_rows=0
if [ -f "$REFERENCE" ]; then
  while IFS=$'\037' read -r selector numerator picks statements; do
    label="selector example $selector${numerator:+ with $numerator}"
    if [ -z "$selector" ]; then
      bad "selector examples: a row has no selector"
      continue
    fi
    example_rows=$((example_rows + 1))
    if ! selector_json="$(flow_json "$selector")"; then
      bad "$label: unreadable selector"
      continue
    fi
    numerator_json='null'
    criterion="$plain_criterion"
    if [ -n "$numerator" ]; then
      if ! wrapped="$(flow_json "$numerator")" ||
        ! numerator_json="$(jq -c 'if length == 1 and (has("bad") or has("good")) then .[] else error("not a numerator") end' <<<"$wrapped" 2>"$tmp/jq.err")"; then
        bad "$label: unreadable numerator"
        continue
      fi
      criterion="$(jq -c '. + {aggregation: "rate", op: "lte", threshold: 1, unit: "%"}' <<<"$wrapped")"
    fi
    if [ "$picks" = "rejected" ]; then
      if [ "$numerator_json" = "null" ] || [ -n "$statements" ]; then
        bad "$label: a rejected row names a numerator and no statements"
        continue
      fi
      example_doc "$selector_json" "$plain_criterion"
      jv -q "$REQ_SCHEMA" "$tmp/example.json" >/dev/null 2>&1 || bad "$label: the schema rejects the selector itself"
      example_doc "$selector_json" "$criterion"
      if jv -q "$REQ_SCHEMA" "$tmp/example.json" >/dev/null 2>&1; then
        bad "$label: marked rejected, and the schema accepts it"
      fi
      continue
    fi
    example_doc "$selector_json" "$criterion"
    jv -q "$REQ_SCHEMA" "$tmp/example.json" >/dev/null 2>&1 || bad "$label: the schema rejects it"
    if ! got="$(jq -r --argjson selector "$selector_json" --argjson numerator "$numerator_json" \
      "$JQ_SELECTOR"' evaluate($selector; $numerator) | "\(.picks) and \(.statements) statements"' <<<"$run_json" 2>"$tmp/jq.err")"; then
      bad "$label: jq failed: $(cat "$tmp/jq.err")"
      continue
    fi
    [ "$got" = "$picks and $statements statements" ] ||
      bad "$label: the table says picks $picks and $statements statements, the rule gives picks $got"
  done < <(table_rows "$REFERENCE" '<!-- selector-examples -->')
fi
[ "$run_rows" -ge 9 ] || bad "selector run floor violated: $run_rows < 9"
[ "$example_rows" -ge 16 ] || bad "selector example floor violated: $example_rows < 16"

if [ ! -f "$REFERENCE" ] || ! tr -s '[:space:]' ' ' <"$REFERENCE" | grep -qi "$RULE_PHRASE"; then
  bad "selector rule: $REFERENCE does not state the $RULE_PHRASE rule"
fi
while IFS= read -r -d '' f; do
  case "$f" in
    "$REFERENCE" | specs/* | ideas/* | .specify/* | .claude/* | .agents/*) continue ;;
    *.md | *.json | *.yaml) ;;
    *) continue ;;
  esac
  [ -f "$f" ] || continue
  if tr -s '[:space:]' ' ' <"$f" | grep -qi "$RULE_PHRASE"; then
    bad "selector rule restated in $f: the canonical text is $REFERENCE"
  fi
done <"$tmp/all_files.z"
if [ "$fail" -eq "$sel_fail_before" ]; then
  ok "selector examples: $example_rows rows agree with the rule over $run_rows run records"
fi

# ---------------------------------------------------------------------------
section "Docs are English"
# Self-test LC_ALL=C Cyrillic UTF-8 byte detector before scanning repository files.
if ! printf '\320\277\321\200\320\270\320\262\320\265\321\202\n' | LC_ALL=C awk '/\320[\200-\277]|\321[\200-\277]/ { f=1 } END { exit !f }'; then
  bad "Cyrillic detector selftest failed to detect Cyrillic"
elif printf 'hello world\n' | LC_ALL=C awk '/\320[\200-\277]|\321[\200-\277]/ { f=1 } END { exit !f }'; then
  bad "Cyrillic detector selftest falsely flagged ASCII"
else
  eng_count=0
  while IFS= read -r -d '' f; do
    case "$f" in
      *.md | *.yaml) ;;
      *) continue ;;
    esac
    [ -f "$f" ] || continue
    eng_count=$((eng_count + 1))
    hit="$(LC_ALL=C awk '/\320[\200-\277]|\321[\200-\277]/ { print NR; exit }' "$f")"
    if [ -n "$hit" ]; then
      bad "non-English text in $f:$hit"
    fi
  done <"$tmp/all_files.z"
  [ "$eng_count" -gt 0 ] || bad "no .md or .yaml file scanned for English text"
  section_ok "no non-English text in $eng_count files"
fi

# ---------------------------------------------------------------------------
printf '\n'
if [ "$fail" -ne 0 ]; then
  printf 'FAIL\n'
  exit 1
fi
printf 'PASS\n'
