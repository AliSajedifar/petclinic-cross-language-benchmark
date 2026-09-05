# PetClinic — Java

Modified from the supplied Spring PetClinic documentation for this distribution.

This implementation uses Spring Boot 4.1.0, Spring MVC, Spring Data JPA,
Hibernate, Thymeleaf, Bean Validation, and H2 in the selected C0 condition.
The Maven artifact version stays `4.0.0-SNAPSHOT`; benchmark versions and
shared purpose are in the [root README](../README.md).

## Prerequisites and recorded environment

[The POM](pom.xml) declares Java 17 as the release target and minimum requirement.
Recorded verification used Eclipse Temurin 21.0.12+8-LTS, Maven 3.9.16,
Windows 11 amd64, and H2 2.4.240. Java 17 was not the recorded test runtime.
The Maven wrapper properties select Maven 3.9.16.

The Windows wrapper previously failed before Maven launch with a PowerShell
`Target[0]` null error. Verification invoked the selected cached Maven 3.9.16
`bin/mvn.cmd` directly. If that wrapper defect occurs, put the same Maven
installation on PATH and use the `mvn` commands below.
No wrapper repair or dependency upgrade is included in this distribution.

## Build inputs and installation

Run from `petclinic-java/`, with the selected JDK configured by JAVA_HOME.
The POM supplies application, test, and build-plugin dependencies.
Maven resolves them through its normal local repository and configured repositories.
Use the existing POM and wrapper properties without changing version pins.

```text
mvn test
```

This resolves missing dependencies when network access is available.
Publication validation reuses the recorded dependency cache.
The [Gradle wrapper JAR](gradle/wrapper/gradle-wrapper.jar), scripts, and build
files are preserved; Gradle is outside the selected verification.

## Start and reset

From `petclinic-java/`, start the default H2 condition:

```text
mvn spring-boot:run
```

Open `http://localhost:8080`. Configuration selects `database=h2` and loads
[the H2 schema](src/main/resources/db/h2/schema.sql) and
[seed rows](src/main/resources/db/h2/data.sql).
Default embedded H2 is in memory; restarting recreates its state.
Schema initialization drops/recreates benchmark tables and replaces their rows.
Do not redirect initialization at a database whose contents must be preserved.
There is no separate Java seed command in this distribution.

JPA uses `ddl-auto=none`; selected SQL controls writable text widths.
Retained JPA length hints do not establish enforced selected H2 limits.
MySQL/PostgreSQL configuration and Docker Compose are retained alternate inputs,
but they are outside the selected H2 result. Compose's optional `conf.d` bind
directory is not shipped or required by the H2 application/tests.

## Complete selected test sequence

From `petclinic-java/`, with Temurin 21 and Maven 3.9.16 selected:

```text
mvn test
```

This includes twenty `ControlledCoreContractTests` cases, nine shared R1
supplementary checks, thirty Java compatibility checks, and native tests.
R1 recorded 109 tests: 107 passed, two MySQL/Docker tests skipped.
Those skips are outside selected H2 and are not skipped canonical TC cases.
The [publication manifest](../release/PUBLICATION_MANIFEST.json) reports fresh
execution separately; earlier PASS receipts are not new execution evidence.
Maven format/checkstyle validation remains enabled.

## Boundaries

The clock is fixed at `2026-09-04T12:00:00Z` in UTC, not wall-clock time.
Birth dates may equal the fixed date; Visit dates must be strictly later.
This research/demo application has no production authorization model.
Actuator exposes development endpoints; these settings are not deployment guidance.
Gradle, CSS regeneration, containers, alternate databases, and native-image
builds are not claimed as verified release paths.
The existing [Java Apache 2.0 license](LICENSE.txt), copyrights, and author notices
are retained. Project-controlled additions, tests, and documentation use
[Apache-2.0](../LICENSE); bundled components retain their respective terms.
Exact upstream commit/tag ancestry remains unknown; see [provenance](../docs/PROVENANCE.md).
