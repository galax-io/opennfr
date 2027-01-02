# Conformance cases

Documents every implementation of the format must treat alike. An SDK in any language runs them, and the gate
(`scripts/verify.sh`) runs them too.

```text
requirementset/{valid,invalid}/     one RequirementSet per file
evaluationreport/{valid,invalid}/   one EvaluationReport per file
pair/{valid,invalid}/<case>/        set.yaml and report.yaml
```

A file under `valid/` is accepted. A file under `invalid/` is rejected, and `<name>.errors.json` beside it (in
a pair, `errors.json`) lists what is wrong:

```json
[{"code": "unknown-field", "path": "/spec/requirements/0/criteria/0/treshold"}]
```

An SDK reports exactly this set of `code` and `path` pairs. Order and message texts are not compared. The gate
reports no codes: it only accepts or rejects.

## Stages

Reading the input, then the apiVersion and kind, then the schema, then the rules, then the pair. The first stage
that finds a problem is the last: it reports every problem it finds and no later stage runs.
An implementation may keep only the first problems of a very long list; no case has more than a few.

## Codes

| Stage | Codes |
|---|---|
| reading | `syntax`, `empty-document`, `multiple-documents`, `duplicate-key`, `anchor`, `alias`, `merge-key`, `timestamp`, `non-finite-number`, `non-string-key`, `not-an-object` |
| version and kind | `unsupported-api-version`, `wrong-kind` |
| schema | `unknown-field`, `missing-field`, `wrong-type`, `not-allowed-value`, `bad-format`, `out-of-range`, `forbidden-combination` |
| rules | `duplicate-predicate`, `guard-taken`, `duplicate-requirement`, `duplicate-predicate-id`, `outcome-mismatch`, `guard-consequence` |
| pair | `set-mismatch`, `requirement-mismatch`, `run-guard-missing`, `run-guard-differs`, `run-guard-paths` |

An implementation may limit the size of its input and report `too-large`. No case uses it.

## Schema keyword to code

| Keyword | Code |
|---|---|
| `additionalProperties` | `unknown-field` |
| `required` | `missing-field` |
| `type` | `wrong-type` |
| `enum`, `const` | `not-allowed-value` |
| `pattern`, `minLength`, `maxLength` | `bad-format` |
| `minimum`, `maximum`, `minItems`, `maxItems`, `minProperties` | `out-of-range` |
| `not`, a `false` schema | `forbidden-combination` |

A failed `anyOf` or `oneOf` is one problem at its place: the code of its branches where they all give the same
one (`missing-field` where each branch only requires a field), and `not-allowed-value` otherwise.

## Path

A JSON Pointer into the document; in a pair, into the report. `unknown-field` points at the field that is not
allowed, `missing-field` at the field that is absent, or at the object where either of several fields would do.
A duplicate points at its second occurrence. `outcome-mismatch` points at the `outcome` field.
`guard-consequence` points at the requirement, criterion or path whose outcome the guard forbids.
