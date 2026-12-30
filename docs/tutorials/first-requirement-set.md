# Write and validate your first `RequirementSet`

In this tutorial we will create a `RequirementSet` YAML document from an empty file, add a latency criterion, a whole-run load guard, and an error-share criterion, catch a schema error with `jv`, and check the document with `scripts/verify.sh`.

## Before we begin

We work in a local clone of the OpenNFR repository with `jv`, `yq` (v4), `jq`, `awk` (supporting ERE interval syntax, such as GNU `awk` or BSD `awk`), `git`, and `base64` installed on `PATH`.

Run all commands below from the repository root.

## Step 1: Create an empty YAML file and run `jv`

First we create an empty file named `examples/checkout-tutorial.yaml` and run `jv` against the `RequirementSet` schema:

```bash
: > examples/checkout-tutorial.yaml
jv schema/opennfr.io/v1/requirementset.schema.json examples/checkout-tutorial.yaml
```

The output should look like this:

```text
schema schema/opennfr.io/v1/requirementset.schema.json: ok

instance examples/checkout-tutorial.yaml: failed
EOF
```

Notice that `jv` exits non-zero and reports `EOF` because an empty file is not a YAML mapping.

## Step 2: Add the envelope and a latency criterion

Next we populate `examples/checkout-tutorial.yaml` with the required envelope (`apiVersion`, `kind`, `metadata`), one whole-run requirement (`selector: {}`), and one latency criterion. We deliberately write `"500ms"` as the threshold so we can see how the schema catches embedded-unit strings:

```yaml
apiVersion: opennfr.io/v1
kind: RequirementSet
metadata:
  name: checkout-tutorial

spec:
  requirements:
    - name: whole-run
      selector: {}
      criteria:
        - metric: loadtest.request.duration
          aggregation: p95
          op: lte
          threshold: "500ms"
          unit: ms
```

We run `jv` again:

```bash
jv schema/opennfr.io/v1/requirementset.schema.json examples/checkout-tutorial.yaml
```

You will notice that `jv` points directly to the offending field:

```text
schema schema/opennfr.io/v1/requirementset.schema.json: ok

instance examples/checkout-tutorial.yaml: failed
jsonschema validation failed with 'file:///path/to/opennfr/schema/opennfr.io/v1/requirementset.schema.json#'
- at '/spec/requirements/0/criteria/0/threshold': got string, want number
```

We separate the number and unit by changing `threshold: "500ms"` to `threshold: 500` — OpenNFR forbids embedded-unit strings so every evaluator compares exact numbers (see [About OpenNFR's design decisions](../explanation/design-decisions.md#mandatory-closed-units)):

```yaml
apiVersion: opennfr.io/v1
kind: RequirementSet
metadata:
  name: checkout-tutorial

spec:
  requirements:
    - name: whole-run
      selector: {}
      criteria:
        - metric: loadtest.request.duration
          aggregation: p95
          op: lte
          threshold: 500
          unit: ms
```

Now we run `jv` again:

```bash
jv schema/opennfr.io/v1/requirementset.schema.json examples/checkout-tutorial.yaml
```

The output should look like this:

```text
schema schema/opennfr.io/v1/requirementset.schema.json: ok

instance examples/checkout-tutorial.yaml: ok
```

Notice that both `schema` and `instance` report `ok`.

## Step 3: Add a load guard

A latency criterion alone passes if the generator only sends a trickle of traffic, so we add a `guards` entry requiring at least `200` requests per second across the whole run — see [About OpenNFR's design decisions](../explanation/design-decisions.md#guards-vs-criteria-and-the-three-outcome-model).

We update `examples/checkout-tutorial.yaml`:

```yaml
apiVersion: opennfr.io/v1
kind: RequirementSet
metadata:
  name: checkout-tutorial

spec:
  requirements:
    - name: whole-run
      selector: {}
      guards:
        - aggregation: rate
          op: gte
          threshold: 200
          unit: "{request}/s"
      criteria:
        - metric: loadtest.request.duration
          aggregation: p95
          op: lte
          threshold: 500
          unit: ms
```

We validate the updated file with `jv`:

```bash
jv schema/opennfr.io/v1/requirementset.schema.json examples/checkout-tutorial.yaml
```

The output should look like this:

```text
schema schema/opennfr.io/v1/requirementset.schema.json: ok

instance examples/checkout-tutorial.yaml: ok
```

Notice that the guard uses `aggregation: rate` without a `metric` because it counts the selected requests themselves.

## Step 4: Add an error-share criterion

Next we add a second criterion to fail if more than `5 %` of requests carry an error, using `bad: {error.type: "*"}` to select the numerator over the requirement's selection:

```yaml
apiVersion: opennfr.io/v1
kind: RequirementSet
metadata:
  name: checkout-tutorial

spec:
  requirements:
    - name: whole-run
      selector: {}
      guards:
        - aggregation: rate
          op: gte
          threshold: 200
          unit: "{request}/s"
      criteria:
        - metric: loadtest.request.duration
          aggregation: p95
          op: lte
          threshold: 500
          unit: ms
        - bad:
            error.type: "*"
          aggregation: rate
          op: lte
          threshold: 5
          unit: "%"
```

We run `jv` to check the completed document:

```bash
jv schema/opennfr.io/v1/requirementset.schema.json examples/checkout-tutorial.yaml
```

The output should look like this:

```text
schema schema/opennfr.io/v1/requirementset.schema.json: ok

instance examples/checkout-tutorial.yaml: ok
```

Notice that both the guard and the second criterion omit `name` while using `aggregation: rate`; predicate identities are scoped independently within `guards` and within `criteria` (see [`RequirementSet` Reference](../reference/requirement-set.md#predicate-identity-predicateid)).

## Step 5: Verify the document with the repository gate

Schema validation does not check YAML-to-JSON portability or predicate identity uniqueness, so we run the repository gate `bash scripts/verify.sh` while `examples/checkout-tutorial.yaml` is in `examples/`:

```bash
bash scripts/verify.sh
```

The captured validation sections for our file look like this:

```text
== Required CLI tools
  ok    jv, yq (mikefarah/yq v4), jq, awk, git, base64 available

== YAML parses and maps one-to-one onto JSON
  ok    examples/checkout-tutorial.yaml
  ok    examples/every-request-is-fast.yaml
  ok    examples/fast-and-reliable.yaml
  ok    examples/nightly-soak-report.yaml
  ok    examples/one-request-is-fast.yaml
  ok    examples/the-run-held-up.yaml
  ok    YAML->JSON selftest (1 clean + 10 forbidden cases) and 6 example(s) passed

== Semantic checker self-tests
  ok    identity selftest: 11 probes hold
  ok    report selftest: 21 probes hold
  ok    cross-doc selftest: 9 probes hold
  ok    rollup_outcomes rejects empty and unknown outcomes

== Examples validate against the schemas
schema schema/opennfr.io/v1/requirementset.schema.json: ok
instance examples/checkout-tutorial.yaml: ok
  ok    examples/checkout-tutorial.yaml [RequirementSet]
...
  ok    identity: 8 lists read; report: 1 document(s) read
```

If `bash scripts/verify.sh` fails on the later GFM table check with an `awk` regex panic, check that your `awk` binary supports `{m,n}` intervals (for example GNU `awk` or BSD `awk` rather than `mawk`).

When we are finished practicing, we remove the scratch file so the repository corpus stays unchanged:

```bash
rm examples/checkout-tutorial.yaml
```

## Next steps

- Write requirements for named requests, nested groups, and quantified selectors in [How to express latency, error-rate, and load-guard requirements](../how-to/express-requirements.md).
- Inspect every field and schema rule in [`RequirementSet` Reference](../reference/requirement-set.md).
- Record post-run evaluator outputs in [How to record post-run load-test results](../how-to/record-evaluation-results.md).
