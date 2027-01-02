# How to check requirements in a Gatling run

## Goal

Make a Gatling run pass or fail by a `RequirementSet` file, on your machine and in CI. `gatling-picatinny` turns the file into ordinary Gatling assertions. Its OpenNFR support is experimental and follows OpenNFR `v0.19.0`.

The steps were run with `gatling-picatinny` `1.32.1`, Gatling `3.13.5`, `gatling-maven-plugin` `4.16.3` and Java 21 (`2027-01-02`).

## Prerequisites

- A Gatling `3.13.x` project on Java 17 or later.
- A `RequirementSet` file that uses only what [Gatling can assert](../reference/gatling.md). To write one, see [How to express requirements](express-requirements.md).

## Steps

### Add `gatling-picatinny` to the build

It is on Maven Central. Keep your own Gatling dependencies, because Picatinny does not bring Gatling.

```xml
<dependency>
  <groupId>org.galaxio</groupId>
  <artifactId>gatling-picatinny_2.13</artifactId>
  <version>1.32.1</version>
  <scope>test</scope>
</dependency>
```

For sbt use `"org.galaxio" %% "gatling-picatinny" % "1.32.1" % Test`, and for Gradle `gatling("org.galaxio:gatling-picatinny_2.13:1.32.1")`.

### Put the requirements in the project

The examples use this file, `src/test/resources/nfr.yaml`:

```yaml
apiVersion: opennfr.io/v1
kind: RequirementSet
metadata:
  name: checkout

spec:
  requirements:
    - name: whole-run
      selector: {}
      criteria:
        - {metric: loadtest.request.duration, aggregation: p99, op: lte, threshold: 500, unit: ms}
        - {bad: {error.type: "*"}, aggregation: rate, op: lt, threshold: 1, unit: "%"}
      guards:
        - {aggregation: count, op: gte, threshold: 50, unit: "{request}"}
```

### Attach the assertions to `setUp`

Scala:

```scala
package demo

import io.gatling.core.Predef._
import io.gatling.http.Predef._
import org.galaxio.gatling.assertions.opennfr.OpenNfrAssertions

class CheckoutScalaSimulation extends Simulation {

  private val httpProtocol = http.baseUrl("http://127.0.0.1:8089")

  private val scn = scenario("checkout").exec(http("POST /checkout").post("/checkout"))

  private val nfr = OpenNfrAssertions.fromYaml("src/test/resources/nfr.yaml")

  setUp(scn.inject(constantUsersPerSec(10).during(10)))
    .protocols(httpProtocol)
    .assertions(nfr)
}
```

Java:

```java
package demo;

import io.gatling.javaapi.core.Assertion;
import io.gatling.javaapi.core.ScenarioBuilder;
import io.gatling.javaapi.core.Simulation;
import io.gatling.javaapi.http.HttpProtocolBuilder;
import org.galaxio.gatling.javaapi.OpenNfrAssertions;

import java.util.List;

import static io.gatling.javaapi.core.CoreDsl.*;
import static io.gatling.javaapi.http.HttpDsl.*;

public class CheckoutSimulation extends Simulation {

  HttpProtocolBuilder httpProtocol = http.baseUrl("http://127.0.0.1:8089");

  ScenarioBuilder scn = scenario("checkout").exec(http("POST /checkout").post("/checkout"));

  {
    List<Assertion> nfr = OpenNfrAssertions.fromYaml("src/test/resources/nfr.yaml");

    setUp(scn.injectOpen(constantUsersPerSec(10).during(10)))
        .protocols(httpProtocol)
        .assertions(nfr);
  }
}
```

The argument of `fromYaml` is a file path, not a classpath resource. A relative path starts at the working directory of the run.

### Run the simulation

```bash
mvn gatling:test -Dgatling.simulationClass=demo.CheckoutSimulation
```

For the Scala class, name `demo.CheckoutScalaSimulation` instead. Maven compiles Scala only with `scala-maven-plugin` in the build.

### Read the verdict and the exit code

A passing run ends with one line for each criterion and guard, and `mvn` exits with `0`:

```text
Global: 99th percentile of response time is less than or equal to 500.0 : true (actual : 76.0)
Global: percentage of failed events is less than 1.0 : true (actual : 0.0)
Global: count of all events is greater than or equal to 50.0 : true (actual : 100.0)
[INFO] BUILD SUCCESS
```

The same run against a server that answers after 700 ms exits with `1`:

```text
Global: 99th percentile of response time is less than or equal to 500.0 : false (actual : 760.0)
Global: percentage of failed events is less than 1.0 : true (actual : 0.0)
Global: count of all events is greater than or equal to 50.0 : true (actual : 100.0)
[INFO] BUILD FAILURE
[ERROR] Failed to execute goal io.gatling:gatling-maven-plugin:4.16.3:test (default-cli) on project opennfr-gatling: Gatling simulation assertions failed ! ForkException -> [Help 1]
```

The lines show the scope and the statistic, not your `name` or `displayName`. A guard is one more assertion: when its line is `false`, the run did not meet the condition your criteria assume, so do not take the other lines as a result.

One metric is not refused although Gatling cannot assert it. For `loadtest.group.duration`, `gatling-picatinny` `1.32.1` logs a warning and checks the cumulated time of the group's requests instead. That time leaves pauses out, so the run can pass although the group took longer than your threshold. Write `loadtest.group.cumulated_duration`, with a threshold for the time without pauses.

An exit code of `1` can also mean that no test ran. When Gatling cannot assert something in the file, `fromYaml` throws and lists what it refused:

```text
org.galaxio.gatling.assertions.opennfr.OpenNfrException: src/test/resources/nfr.yaml is not a renderable OpenNFR document:
  - checkout/p99: selector [http.route] is not an assertion path: Gatling addresses assertions by recorded group and request names only
  - checkout/p95: selector [http.route] is not an assertion path: Gatling addresses assertions by recorded group and request names only
[ERROR] Failed to execute goal io.gatling:gatling-maven-plugin:4.16.3:test (default-cli) on project opennfr-gatling: Gatling failed. ForkException -> [Help 1]
```

### Use it in CI

1. [Validate the file](validate-documents.md) against the schema. This catches a misspelled optional key, such as `gaurds` for `guards`, which the renderer skips without an error.
2. Run the same `mvn gatling:test` command as a job step. Its non-zero exit code fails the job, so you need no separate check of the results.
3. Keep `target/gatling`, the HTML report, as a job artifact, also when the step fails.

For a complete GitHub Actions workflow with sbt, follow the [CI tutorial](https://github.com/galax-io/demo-repository/blob/main/docs/tutorials/ci.md).

### Move run guards under a requirement

`gatling-picatinny` `1.32.1` reads `guards` under a requirement, but [not `spec.guards`](../reference/gatling.md#preconditions-and-binding-behavior). It ignores `spec.guards` without an error: a run at 10 requests per second passed with a run guard of at least 200, and printed no line for it.

Until the renderer reads it, write the condition under a requirement with `selector: {}`, next to its `criteria`:

```yaml
spec:
  requirements:
    - name: whole-run
      selector: {}
      guards:
        - {aggregation: rate, op: gte, threshold: 200, unit: "{request}/s"}
      criteria:
        - {metric: loadtest.request.duration, aggregation: p99, op: lte, threshold: 500, unit: ms}
```

The same run then fails:

```text
Global: mean requests per second is greater than or equal to 200.0 : false (actual : 10.0)
```

## Final Result

The run is checked when the console shows a line for every criterion and guard in your file and the exit code follows them. Under `{loadtest.request.name: "*"}`, expect a line for each recorded request. The renderer only builds assertions: it writes no [`EvaluationReport`](../reference/evaluation-report.md).

## Next Steps

- [Gatling Target Reference](../reference/gatling.md): what Gatling can and cannot assert.
- [Picatinny: enforce requirements with OpenNFR](https://github.com/galax-io/gatling-picatinny/blob/main/docs/how-to/enforce-nfr-assertions-with-opennfr.md): the renderer's own guide, with Kotlin.
- [Tutorial: set requirements and get a verdict](https://github.com/galax-io/demo-repository/blob/main/docs/tutorials/requirements.md): requirements on a demo shop.
- [Tutorial: run a load test in GitHub Actions](https://github.com/galax-io/demo-repository/blob/main/docs/tutorials/ci.md).
