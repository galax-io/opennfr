# Explanation

Background and rationale behind OpenNFR's architecture, vocabulary, and scope boundaries. Read these pages to understand *why* the format is shaped the way it is; consult [Reference](../reference/index.md) for exact field and target rules.

- **[About the problem OpenNFR solves](why-opennfr.md)** — Why existing tools and specs (OpenSLO, Keptn, k6 thresholds, Taurus PassFail, `gatling-picatinny`, SLA4OAI) do not yield portable load-test requirements, and why OTLP transport alone is not a vocabulary.
- **[About OpenNFR's design decisions](design-decisions.md)** — Why OpenNFR chooses structured fields over string DSLs, rejects unknown keys, separates `guards` from `criteria`, shares `rate` across three shapes, and requires closed units with exact decimal conversion.
- **[About vocabulary, vantage point, and target boundaries](vocabulary-and-vantage.md)** — Why client vs. server vantage forced retiring `http.client.request.duration`, why group wall-clock and cumulated durations are separate metrics, why JMeter is post-run only, and what remains outside the format.
