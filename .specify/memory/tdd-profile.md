---
detected_at: 1cc8cb8
ecosystems: [bash]
default: bash
stacks:
  bash:
    cwd: .
    runner: bash
    single: null
    file: 'bash {file}'
    suite: 'rc=0; for t in scripts/*_test.sh .githooks/*_test.sh; do bash "$t" || rc=1; done; [ "$rc" = 0 ]'
    watch: null
    coverage: null
    mutation: null
    acceptance: bash scripts/verify.sh
    property: null
    approval: null
    contract: null
    test_glob: "{scripts,.githooks}/*_test.sh"
    exemplar:
      unit: scripts/check-speckit_test.sh
      acceptance: scripts/release_workflow_test.sh
    helpers:
      - scripts/identity.py
      - scripts/mdlinks.py
verified: [file, suite, acceptance]
suite_baseline: green
suite_seconds: 26
---

# TDD Stack Profile

## Conventions to match

- There is no application runtime codebase yet (`schema/opennfr.io/v1/requirementset.schema.json`, `examples/*.yaml`, `scripts/`, `.githooks/`).
- Shell test scripts live alongside the scripts they test as `scripts/*_test.sh` and `.githooks/*_test.sh`. Each script is hermetic: it creates a `mktemp -d` directory cleaned by `trap 'rm -rf "$tmp"' EXIT`, builds temporary git repos and stubbed binaries on `PATH`, tracks `pass`/`fail` with `✓`/`✗`, and exits non-zero on failure.
- `scripts/verify.sh` is the authoritative CI gate (`.github/workflows/verify.yml`): it runs via `uv run --no-project` with pinned `pyyaml==6.0.3` and `jsonschema==4.26.0`, checking YAML parsing, JSON-mapping invariants, schema validation of `examples/*.yaml`, `identity.selftest()` (6 probes), `mdlinks.selftest()`, 24 embedded schema examples and 58 rejection closures, Gatling assertion probes, 346 internal markdown links, `docs/` isolation, and English-only text across 221 files.
- `scripts/identity.py` and `scripts/mdlinks.py` hold shared verification logic together with their own built-in `PROBES`/`SELFTEST` fixtures executed on every `scripts/verify.sh` run; reuse them rather than duplicating link or identity rules.
- Exemplars to imitate: `scripts/check-speckit_test.sh` for unit/script tests, `scripts/release_workflow_test.sh` for multi-step workflow acceptance tests.

## Notes and constraints

- **Observed baseline times:** The bash test suite (`scripts/check-speckit_test.sh` 25 passed, `scripts/release_workflow_test.sh` 36 passed, `.githooks/post-checkout_test.sh` 16 passed — 77 assertions total) completed in ~25.7s (`suite_seconds: 26`). `bash scripts/verify.sh` completed in ~1.2s (PASS).
- **`single` is `null`:** Standalone `*_test.sh` scripts have no per-test filter flag; run the whole file via `file` (`bash {file}`).
- **Python invocation rule:** `scripts/verify.sh` requires `uv` (`uv run --no-project ... python -I`); never invoke bare `python3` or `pip`. Running `scripts/verify.sh` creates `scripts/__pycache__/` when importing `scripts/identity.py` and `scripts/mdlinks.py` — keep `__pycache__/` out of git commits.
- **Unverified / absent capabilities:**
  - `watch: null` — no watch runner is configured or verified.
  - `coverage: null` — no coverage tool is configured for the shell test scripts or `verify.sh` probes.
  - `mutation: null` — no mutation tool is configured; use deliberate-mutant spot checks during verification.
  - `property: null`, `approval: null`, `contract: null` — no property-based, approval, or contract-testing tools are configured.
