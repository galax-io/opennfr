# Turn two sentences into your first requirement file

In this tutorial we will turn two sentences about a checkout service into a `RequirementSet`, the OpenNFR file that holds performance requirements:

> 95 % of checkout requests answer within 500 ms.
>
> Fewer than 5 % of checkout requests fail.

The file names no load testing tool. We will check it with `jv`, a JSON Schema validator, until `jv` reports `ok`. We do not need a clone of the OpenNFR repository.

## Before we begin

We need:

- a shell on Linux, macOS, or Windows with WSL;
- [Go](https://go.dev/dl/) 1.21.1 or newer, to install `jv`;
- network access, also after the install: `jv` reads the schema from `raw.githubusercontent.com`.

## Step 1: Make a directory and install `jv`

We work in a new, empty directory:

```bash
mkdir checkout-requirements
cd checkout-requirements
```

Now we install `jv` and save the address of the schema, the file that decides what a `RequirementSet` may contain. We use the schema of release `v0.20.0`:

```bash
go install github.com/santhosh-tekuri/jsonschema/cmd/jv@v0.7.0
export PATH="$(go env GOPATH)/bin:$PATH"
SCHEMA=https://raw.githubusercontent.com/galax-io/opennfr/v0.20.0/schema/opennfr.io/v1/requirementset.schema.json
jv --version
```

`go install` may first list what it downloads. The output ends like this:

```text
github.com/santhosh-tekuri/jsonschema/cmd/jv v0.7.0
github.com/santhosh-tekuri/jsonschema/v6 v6.0.1
github.com/spf13/pflag v1.0.5
golang.org/x/text v0.14.0
gopkg.in/yaml.v3 v3.0.1
```

`PATH` and `SCHEMA` are set only in this terminal, so we stay in it.

## Step 2: Write the first sentence

We create `checkout.yaml` with the first sentence in it, and check it. We write the threshold as `"500ms"`. This is a mistake, made on purpose to see how `jv` reports one.

```bash
cat > checkout.yaml <<'EOF'
apiVersion: opennfr.io/v1
kind: RequirementSet
metadata:
  name: checkout-perf

spec:
  requirements:
    - name: checkout
      selector:
        loadtest.request.name: POST /checkout
      criteria:
        - metric: loadtest.request.duration
          aggregation: p95
          op: lte
          threshold: "500ms"
          unit: ms
EOF
jv "$SCHEMA" checkout.yaml
```

`jv` refuses the file:

```text
schema https://raw.githubusercontent.com/galax-io/opennfr/v0.20.0/schema/opennfr.io/v1/requirementset.schema.json: ok

instance checkout.yaml: failed
jsonschema validation failed with 'https://raw.githubusercontent.com/galax-io/opennfr/v0.20.0/schema/opennfr.io/v1/requirementset.schema.json#'
- at '/spec/requirements/0/criteria/0/threshold': got string, want number
```

The first `ok` is about the schema itself. Our file is the `instance`.

The file holds one requirement with one criterion, a condition the service has to meet:

- `selector` says which requests it is about: those your load test records under the name `POST /checkout`, outside any group.
- `metric` says what to measure: how long each request took, as the load generator saw it.
- `aggregation: p95` is the 95th percentile: 95 of every 100 requests took this long or less.
- `op: lte` means "less than or equal to" the `threshold`, which is counted in `unit`.

## Step 3: Fix the mistake

The last line of the output says where and what: in the first requirement, in its first criterion (`jv` counts from `0`), `threshold` is a string and has to be a number. The unit already has a field of its own.

Open `checkout.yaml` in an editor, change `threshold: "500ms"` to `threshold: 500`, and save. Then check again:

```bash
jv "$SCHEMA" checkout.yaml
```

```text
schema https://raw.githubusercontent.com/galax-io/opennfr/v0.20.0/schema/opennfr.io/v1/requirementset.schema.json: ok

instance checkout.yaml: ok
```

## Step 4: Add the second sentence

The second sentence is about the same requests, so it becomes a second item under `criteria`. We add it to the end of the file. The spaces at the start of each line matter:

```bash
cat >> checkout.yaml <<'EOF'
        - bad:
            error.type: "*"
          aggregation: rate
          op: lt
          threshold: 5
          unit: "%"
EOF
jv "$SCHEMA" checkout.yaml
```

```text
schema https://raw.githubusercontent.com/galax-io/opennfr/v0.20.0/schema/opennfr.io/v1/requirementset.schema.json: ok

instance checkout.yaml: ok
```

This criterion has no `metric`. `bad` picks the failed requests out of the selected ones: those that have an `error.type`, whatever its value. With `bad`, `aggregation: rate` means their share. "Fewer than" is `lt`, "less than".

## Step 5: State the load the sentences assume

A test that sends ten fast requests would meet both criteria and tell us little. So we add a guard: a condition the test run has to meet before the criteria can show that the service passed. Ours is at least 200 `POST /checkout` requests per second.

```bash
cat >> checkout.yaml <<'EOF'
      guards:
        - aggregation: rate
          op: gte
          threshold: 200
          unit: "{request}/s"
EOF
jv "$SCHEMA" checkout.yaml
```

```text
schema https://raw.githubusercontent.com/galax-io/opennfr/v0.20.0/schema/opennfr.io/v1/requirementset.schema.json: ok

instance checkout.yaml: ok
```

With neither `metric` nor `bad`, `rate` counts the requests themselves, per second. `gte` means "greater than or equal to". A load that every requirement of a file assumes can be written once instead, as a [run guard](../reference/requirement-set.md#run-guards).

## The finished file

```bash
cat checkout.yaml
```

```yaml
apiVersion: opennfr.io/v1
kind: RequirementSet
metadata:
  name: checkout-perf

spec:
  requirements:
    - name: checkout
      selector:
        loadtest.request.name: POST /checkout
      criteria:
        - metric: loadtest.request.duration
          aggregation: p95
          op: lte
          threshold: 500
          unit: ms
        - bad:
            error.type: "*"
          aggregation: rate
          op: lt
          threshold: 5
          unit: "%"
      guards:
        - aggregation: rate
          op: gte
          threshold: 200
          unit: "{request}/s"
```

In words, about the requests named `POST /checkout`:

- 95 % of them take 500 ms or less;
- fewer than 5 % of them fail;
- and the test run counts as proof of this only if it reached at least 200 of these requests per second.

For your own service, change the request name to the one your load test records, and change the numbers. A request inside a group also needs its group named: see the [selection rules](../reference/requirement-set.md#selection-rules).

`jv` has checked the file against the schema. It has not run a load test, and there are things [the schema does not check](../reference/requirement-set.md#what-the-json-schema-does-not-check).

## Next step

[Check your requirements with Gatling](../how-to/check-with-gatling.md) to get a pass or fail from a load run.

To write other kinds of requirements, see [How to express latency, error-rate, and load-guard requirements](../how-to/express-requirements.md). For every field, see the [`RequirementSet` Reference](../reference/requirement-set.md).
