# About OpenNFR's design decisions

OpenNFR trades brevity and tool-specific shortcuts for one property: a requirement document means one thing, regardless of which tool reads it, and fails loudly whenever a check cannot be trusted.

## Structure over embedded string grammars

A predicate uses four explicit fields — `aggregation`, `op`, `threshold`, and `unit` — instead of a compact string such as `"p95 < 500ms"`.

Any string grammar embedded inside a specification must be reimplemented identically by every backend that parses it — and in practice two backends rarely agree on edge cases like whitespace, operator precedence, or decimal units. Using structured YAML fields and word operators (`lt`, `lte`, `gt`, `gte`, `eq`, `neq`) eliminates expression parsing and avoids escaping `<` or `>` across YAML, XML, and shell pipelines. For the exact field schema, see [the `RequirementSet` reference](../reference/requirement-set.md#predicate).

## Strict validation and "no silent green"

Under lenient parsing, a misspelled key such as `agregation:` silently drops a constraint and turns a failing run green. OpenNFR rejects unknown fields at every level (`additionalProperties: false`), leaving only three intentionally open maps: `selector` (in `RequirementSet`, whose keys are attribute names), `spec.run.attributes` (in `EvaluationReport`, whose keys are OpenTelemetry run attributes), and `metadata.annotations` (the sole extension point).

The same principle governs why `selector` is required rather than defaulted (`selector: {}` makes whole-run pooling an explicit decision) and why `metadata.annotations` is read by nothing in the format. An escape hatch that tools never evaluate cannot quietly turn into an undocumented feature.

## Selection once per requirement

An earlier design placed the selector inside an `indicator` object on each criterion. That forced a single human requirement — *"checkout is fast and reliable"* — to split into two separate requirements repeating the same selector, creating two places to update whenever an endpoint is renamed.

Moving `selector` onto the requirement lets one requirement carry all latency, error, and guard predicates for that selection. Because `bad` and `good` predicates narrow the requirement's own selection rather than replacing it, the denominator is never written twice and the two sides cannot drift apart.

## Guards vs. criteria and the three-outcome model

The most common failure mode in load testing is a test meant to push 200 requests per second that actually pushed 5, reporting an immaculate p95 latency because the system was never under load. None of the surveyed formats distinguishes *the system failed* from *the test did not reach the intended regime*.

OpenNFR separates `guards` (conditions about the run) from `criteria` (conditions about the system) while giving both the same predicate structure. Originally, a violated guard was meant to produce a fourth `inconclusive` outcome. That fourth state was withdrawn because no surveyed load generator can report it natively — and a construct no tool can honor becomes a silent green of its own.

Instead, post-run evaluation in [`EvaluationReport`](../reference/evaluation-report.md) uses a closed three-outcome vocabulary — `pass`, `fail`, and `not-assertable` — paired with closed `reason` codes:

- When a guard violates its threshold, the guard records `outcome: fail` (`reason: threshold-not-met`), while every criterion under that requirement and the requirement itself record `outcome: not-assertable` (`reason: guard-violated`).
- Green latency under an under-delivered run is never reported as `pass`, and the system under test is not blamed for a generator or environment shortfall.
- Separate states like `warn`, `noData`, `skipped`, or `error` were rejected so consumers never disagree on outcome naming; the cause lives in `reason` instead.

A condition of the whole run is written once, in `spec.guards`. A selector binds everything under its requirement, so a run condition under an endpoint requirement would be a condition about that endpoint, and a requirement made only to hold a guard would need a criterion nobody meant. Giving a guard a selector of its own was rejected for the same reason the selector sits on the requirement: the run condition would be written again in every requirement that assumes it.

## One `rate` word across three predicate shapes

`rate` means per-second throughput when a predicate has neither `metric` nor `bad`/`good`, fraction share when `bad` or `good` is present, and metric observations per second when `metric` is present.

Sharing one word across three shapes is a deliberate compromise: minting separate names (such as `throughput` or `share`) would force every consumer to learn and carry extra vocabulary to distinguish cases the predicate's own keys already disambiguate. Allowing `count` and `rate` alongside `metric` also stays valid in the schema even when a target like Gatling cannot render them: narrowing the JSON Schema to what one tool can assert would shrink the format to that tool's limitations.

## Mandatory closed units

Every predicate requires a `unit` drawn from a closed enumeration of 17 values rather than accepting full UCUM syntax or leaving units optional.

A bare threshold such as `0.1` is ambiguous between one tenth and one thousandth (which OpenSLO resolves with mutually exclusive `target` and `targetPercent` fields). Requiring `unit` resolves the ambiguity with one field shape, while keeping the list closed catches typos like `mss` during schema validation without needing a UCUM parser. Binary data units (`KiBy`, `MiBy`, `GiBy`) are used exclusively so decimal prefixes (`kB`, `MB`) cannot introduce 2.4 % discrepancies.

Thresholds are compared after canonicalization using **exact decimal arithmetic** rather than binary floating-point multiplication (so `1.001 s` converts cleanly to `1001 ms` without `1000.9999999999999` rounding drift). A JSON Schema `multipleOf` precision bound was rejected because JSON Schema Draft 2020-12 does not mandate decimal arithmetic — and `jsonschema` `4.26.0` (checked `2026-09-01`) rejected `1.001` under `multipleOf: 0.001` in binary float division.
