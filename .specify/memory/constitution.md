# opennfr Constitution

## Scope

This repository owns the OpenNFR format for load testing requirements and post-run evaluation results: its JSON Schemas (`RequirementSet` and `EvaluationReport`), the documentation (`README.md` and `docs/`) that describes every field and what a target can assert, the glossary, the corpus of examples, the gate that validates them, and language SDKs under `sdk/<lang>/` (Go first, with JVM, Python, and other languages following) that remain subordinate to the schemas and target descriptions.

## Core Principles

### I. Vocabulary Before Features (NON-NEGOTIABLE)

The vocabulary is the product. It comes before any implementation in this repository, and a term is
harder to withdraw than a feature.

- A new term MUST appear in `GLOSSARY.md` before it appears in an example, a
  schema, or an implementation.
- Every glossary entry MUST record at least one rejected alternative and the reason it
  was rejected. The rejection outlives the term it protects.
- Renaming a term MUST update `GLOSSARY.md` in the same change, and the entry MUST record
  what the old term got wrong. The argument for a rename lives in its issue.
- Naming disagreements MUST be argued in an issue before files change.
- Every change to a term MUST update `GLOSSARY.md` in the same change, and a change that contradicts a decision
  recorded in `GLOSSARY.md` MUST amend that entry.
- Any OpenTelemetry name the format borrows and any field name that appears in a published example are
  compatibility-sensitive: they MUST NOT change without an issue that argued the change, and a `GLOSSARY.md` entry
  recording the alternative that was rejected.

**Rationale**: every added word is a permanent cost paid by every reader and every
implementation. The surveyed formats did not fail for lack of features; they became
unusable across tools because their words meant different things in different places.

### II. Borrow Names, Never Invent Them

- A metric or attribute name MUST come from OpenTelemetry semantic conventions whenever
  an equivalent exists there.
- Names of our own are permitted only under the `loadtest.*` namespace, and only where
  semconv has no equivalent.
- Aliases and second spellings for the same concept are FORBIDDEN, including
  human-friendly shorthands.
- Derived quantities (throughput, error rate) MUST NOT become metrics. They are computed by
  aggregation from metrics that already exist.
- Composite quantities MUST NOT become metrics either, for the opposite reason: they reduce to
  no construct the format has. apdex is the case on the record, and `ideas/ideas.md` carries what
  would have to become true before it could enter.

**Rationale**: a second vocabulary is a second source of truth, and the two diverge as
soon as either changes. Borrowing is also what makes a result report correlate with the
traces of the same run without glue.

### III. No Silent Green (NON-NEGOTIABLE)

Nothing may report success by omission.

- Every behavior change is driven by a test that failed first, run via the verified commands in
  `.specify/memory/tdd-profile.md`: a test exists and has been observed failing, for the right
  reason, before the code that makes it pass; failure output is recorded in
  `specs/<feature>/tdd/cycle-log.md`.
- Test tasks are not optional: `tasks.md` places each behavior's test task before its
  implementation task, and the implementation task is not started until the test is red.
- Tests are never weakened, skipped, deleted, or filtered out to reach green. When a test
  and the code disagree, `spec.md` decides which is wrong.
- Every acceptance criterion in `spec.md` has at least one acceptance test that exercises the
  real entry point.
- Refactoring happens only on a green suite while keeping behavior tests intact.
- Test strength is verified, not assumed: mutation testing on the changed files where a
  mutation tool exists, and a deliberate-mutant spot check where it does not.
- A schema rule and a gate check are behaviour like code: each is driven by a test observed failing first, and when a
  test and the gate disagree, `spec.md` decides which is wrong.
- Refactoring MUST NOT change a test in the same commit as a behavior change.
- An unknown field in an input document MUST be a parse error, not an ignored key.
- Any check that cannot run MUST fail rather than skip, and any check that scanned nothing MUST
  say so. A suite that skips reads exactly like a suite that passes.
- Any artifact nothing validates MUST say so in its own text.
- The gate MUST NOT be weakened to let a change pass; a weakening that is meant is justified where the change is
  reviewed, not in the script.
- **Documentation-only comments:** Code comments MUST be used strictly for documentation
  attached to packages or declarations (public API docs, docstrings, generated or contract
  documentation) and mandatory tool directives (`// Deprecated:`, `//nolint:` with reason,
  `//go:`, `# shellcheck disable=`, action SHA version pins, or compiler-warning suppressions).
  Explanatory comments inside function, method, or test bodies — whether explaining what or
  why, or excusing hacks, workarounds, or unclear code — are FORBIDDEN: fix the underlying
  code or design so it is self-explanatory. Where code you change holds such a comment, remove
  it and rework the code it excuses.

**Rationale**: this is the failure mode the entire format exists to address. A load test that
under-delivered its load shows green thresholds and a false verdict, and no surveyed format
catches it. A project built to fix that must not reproduce it.

### IV. Honest Status

- A document MUST NOT read as more settled than it is. Notes are labelled as notes.
- A construct's status MUST reflect reality. Nothing may be described as working, checked
  or supported until something in this repository demonstrates it.
- Verified facts MUST be separated from speculation, and the reader MUST be able to tell
  which is which without reading the git history.
- A claim about an external tool MUST be checked against that tool's documentation and
  carry the date it was checked.

**Rationale**: a design notebook presenting itself as a specification attracts the wrong
contributions and, worse, invites someone to build against names that will change.

### V. Structure Over Grammar

- Format fields MUST be validatable by a schema without a bespoke parser.
- String DSLs and embedded expressions are FORBIDDEN in the format's own documents.
- Value sets MUST be closed enumerations rather than open grammars.
- Any construct that would require custom decoding logic MUST be justified in the issue that
  proposes it, naming what it buys and what it costs.

**Rationale**: a grammar inside a specification has to be reimplemented, identically, in
every backend that reads it — and it never is. This is precisely where the string-DSL
formats this project surveyed fail.

### VI. The Requirement Is Target-Blind

One document means one thing because the document — not the machinery under it — is the thing
that stays free of targets.

- A requirement document MUST NOT name a target: not in a field, a value, a metric name, or an
  example. It carries no per-target section, override or conditional.
- A target's **description** is what a renderer reads to turn a requirement document into that
  target's assertions. The correspondence between the document's vocabulary and a target's own
  MUST live there, and there MUST be exactly **one** description per target: a second copy is
  what drift is made of. A description MAY be a section of an existing document. A gate that
  implements a description is not a second description — it MAY name the reason a row gives,
  and MUST NOT carry a second copy of the rows.
- Adding a target MUST NOT change the format, the schema, or the published corpus, and MUST NOT
  change any existing document other than the one holding the target descriptions.
- A target's own statistic MAY decide the run. That is what an assertion-first format is: the
  target computes its percentile, asserts against it, and reports. This project does not
  recompute it. What the format MUST NOT do is imply that two targets asserting the same
  criterion compute the same number. Where a derivation differs — how a percentile is taken,
  at what vantage point a measurement is made, in what unit and at what precision a threshold
  is held — that difference MUST be recorded in each target's description, dated and sourced,
  and MUST NOT be closed by the format.
- A measurement taken at one vantage point MUST NOT stand in for one taken at another. A load
  generator measures latency as a client; a production stack usually measures it as a server.
  A gap is declared, never filled by the nearest available number.
- Post-run evaluation of decoded run measurements is in scope alongside assertion rendering.
  A requirement document remains target-blind; a result document (`EvaluationReport`) MUST
  declare which evaluator implementation and version produced the statistics and, when estimation
  applies, SHOULD declare the estimation method and error bound, because estimated percentiles
  differ across implementations.
- A statement about a target that no renderer reads is not a description, and `specs/` is read as history, not as one.
- Requirement documents MUST remain portable: neither the target that will assert a requirement nor the source of any
  measurement is part of the requirement.
- Support for any target MUST be expressible as data — a description of that target — and not as code in a reference
  implementation. A target list that only maintainers can extend is not tool-agnostic.

**Rationale**: what carries the portability claim is the document: the same file, unedited,
reaching a second target through a second description. That is checkable — two renderings, one
file. Two targets asserting one criterion do not necessarily produce the same number, and no rule
here can make them; the most the format can honestly promise is that the *statement* is one
statement, and that every place the targets disagree is written down where a reader will find
it — in one place, because two copies drift.

### VIII. Ideas Are Parked, Not Merged

Unsettled work is contained, and the containment is checkable rather than declared.

- `ideas/` holds **ideas and nothing else**: constructs the format does not have, each to be
  built, reworked or dropped. Documentation of what the format *is* lives in `README.md` and
  `docs/` and MUST NOT live in `ideas/`.
- **Nothing outside `ideas/` may link into it.** An outside reference names a path in prose,
  inside a code span, never as markdown link syntax. Links out of `ideas/` into the format
  (`README.md`, `docs/`, `GLOSSARY.md`) are permitted and expected — an argument about a
  construct has to name what it would change.
- Every idea MUST state what would have to become true before it could enter the format.
- `scripts/verify.sh` MUST fail on any markdown link crossing the boundary the wrong way, and
  `git rm -r ideas && bash scripts/verify.sh` MUST stay green. `specs/` is exempt: it is read as
  history, not as documentation.

**Rationale**: the failure this prevents is "it mostly works, call it v1". A notice on something
load-bearing is not containment, which is why the boundary is a gate and not a convention. The
property bought is one you can run: every idea can be dropped in a single operation without
breaking a real document. An idea nobody can cheaply abandon is an idea that gets kept for the
wrong reasons.

### IX. A Construct Is Admitted Only When A Target Can Assert It

- A `RequirementSet` construct MUST NOT enter the format unless at least one surveyed target can
  assert it exactly. A construct is never admitted on the promise that something will be able to
  check it later. This is a floor and not a licence: one target being able to assert a construct is
  necessary for admission and is not by itself sufficient, and a construct MUST NOT enter the
  format solely to reach one target's feature.
- **Result-document constructs (`EvaluationReport`) are governed by a producer floor instead.**
  They enter the format only when at least one real post-run evaluator produces them, and remain
  bound by Principles I, II, III, and V (closed vocabulary, no silent green, no string DSLs).
- **The published `RequirementSet` corpus MAY be narrower than the format, and the format MUST NOT
  be narrowed to match it.** `RequirementSet` examples are restricted to what a real target can
  run, because an example nothing can execute teaches a shape nobody can use. The schema keeps
  what no target reaches, and the field description says which parts those are. `EvaluationReport`
  examples are restricted to shapes a real post-run evaluator can produce.

**Rationale**: a construct nothing can assert is a silent green of its own, and a format cut down
to what one tool runs today is that tool's format.

## Governance

- This constitution supersedes every other practice document in the repository; `AGENTS.md`
  MUST agree with it, and where the two conflict this document wins. Any other document that
  contradicts it is wrong and MUST be fixed.
- It is changed by a pull request that the maintainer merges. An amendment states which principle
  is added, altered or removed, and why the current wording fails. It MAY travel with the work
  that motivated it; the pull request then says so in its first paragraph and shows what breaks
  without it.
- Versioning: MAJOR — a principle or a binding constraint is removed, or redefined in a way that
  permits what it previously forbade, or an item is removed from the compatibility-sensitive
  surfaces; MINOR — a principle is added or materially expanded; PATCH — wording with no change of
  obligation. The highest of these that applies governs.
- A principle keeps its number when its heading changes, and the number of a removed principle is
  not reused: numbers are cited from documents, the gate and specifications.
- A violation is fixed or the constitution is amended, never silently accepted.
- A plan's Constitution Check names only the principles the change touches.

**Version**: 8.0.0 | **Ratified**: 2026-08-10 | **Last Amended**: 2027-01-01
