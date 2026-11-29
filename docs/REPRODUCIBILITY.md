# Reproducing the application checks

Use the four [language quickstarts](../README.md#run-an-application) for the current branch. The results below are from Windows x64 on 2026-11-30, with the programs launched from their own directories in a checkout whose path contained spaces. Each language used a separate disposable database. None of the four routes requires an external database service.

## Installation, execution and limits

| Stack | Dependency installation | Build | Startup and application check | Native tests |
|---|---|---|---|---|
| Java | Maven 3.9.16 wrapper with an empty local artifact repository, Temurin 21.0.12 | Executable Spring Boot JAR, format and Checkstyle checks enabled | Packaged JAR on loopback, H2 schema and fixture loaded at startup, shared workflow passed | 20/20 focused contract cases. The initial full suite reported 109, with 107 passing and two MySQL tests skipped. PostgreSQL stopped at its Docker availability check. A [separate Docker run](#docker-backed-java-integration-tests) passed both tests on each database. |
| JavaScript | Node 22.23.2 and npm 10.9.8, fresh `npm ci` from the lock, native better-sqlite3 loaded | Application runs directly from CommonJS source | Separate seed and Express server processes used the same SQLite file, shared workflow passed | 74/74 via `npm.cmd test`, including 29 native contract/readiness checks. The memory-store suite exercises the same 20 case identities again. |
| Go | Go 1.26.5, empty module and build caches, `go mod download` and `go mod verify` | Windows amd64 executable with CGO and LLVM-MinGW Clang 23.1.0 | Separate seed process, then compiled server with embedded templates and SQLite, shared workflow passed | All packages passed, 27 passing top-level test functions including the parent of the 20 TC subtests. No failed or skipped tests. |
| Python | Fresh CPython 3.11.9 venv, pip downloads and cached wheels, `pip check` passed. SQLite 3.45.1 and SQLAlchemy 2.1.9 | Application runs directly from Python source | Flask factory served the seeded SQLite file. Ordinary CSRF-protected startup and explicit C0 startup both exercised | 42/42 via pytest, including the 20 contract cases and a separate ordinary-profile security check. |

**Shared live workflow.** Starting from the canonical fixture, a surname prefix search for `Fran` opened George Franklin's detail page with Leo. Searching for `Dav` returned Betty and Harold. The first `/vets?page=1` JSON page had the expected five surnames in order and Linda Douglas's two sorted specialties. A missing owner returned 404. Submitting Alice Zephyr through each controlled owner's form succeeded and a new prefix search read back the submitted phone number. Each request used its application's form fields. Python's ordinary profile separately returned 400 for the tokenless submission. Servers were stopped and their listener ports checked after shutdown.

The tests exercise pet and visit mutations beyond that live workflow. Gradle, native images, other operating systems and downstream parser-to-decomposition execution were outside this run. The JavaScript installation used the matching native addon on Windows x64. Python's direct requirements are pinned, so transitive versions can differ between installations.

## Docker-backed Java integration tests

On 2026-11-30, a clean checkout of [`a0aca62`](https://github.com/AliSajedifar/petclinic-cross-language-benchmark/commit/a0aca62dca08955d19ddb1fe6a05bdc5a8eb5190) ran the two integration classes with Temurin 21.0.12, Maven 3.9.16, Docker Engine 29.8.0 (Linux amd64) and Compose 5.5.1.

| Test class | Database reported by JDBC | Surefire result |
|---|---|---|
| [MySqlIntegrationTests](../petclinic-java/src/test/java/org/springframework/samples/petclinic/MySqlIntegrationTests.java) | MySQL 9.7.4 from `mysql:9.7`, started by Testcontainers | 2 passed, 0 failed, 0 errors, 0 skipped |
| [PostgresIntegrationTests](../petclinic-java/src/test/java/org/springframework/samples/petclinic/PostgresIntegrationTests.java) | PostgreSQL 18.4 from `postgres:18.4`, started by Compose | 2 passed, 0 failed, 0 errors, 0 skipped |

On each backend, `findAll` called the vet repository twice without an exception. `ownerDetails` requested `GET /owners/1` from the running application and asserted HTTP 200. The 20-case Java contract result above remains specific to H2.

To repeat the focused run, start a fresh PowerShell session in `petclinic-java/` with Docker running. Give Compose its own project name before launching Maven. The temporary override changes the PostgreSQL port in the [repository Compose file](../petclinic-java/docker-compose.yml) to an ephemeral loopback port. Testcontainers assigns the MySQL port.

```powershell
$project = 'pcverify' + [guid]::NewGuid().ToString('N')
$env:COMPOSE_PROJECT_NAME = $project
$base = (Resolve-Path docker-compose.yml).Path
$overlay = Join-Path ([IO.Path]::GetTempPath()) "$project.yaml"
Set-Content -LiteralPath $overlay -Value 'services: {postgres: {ports: !override ["127.0.0.1::5432"]}}' -ErrorAction Stop
$env:SPRING_DOCKER_COMPOSE_FILE = "$base,$overlay"
try {
    .\mvnw.cmd '-Dtest=MySqlIntegrationTests,PostgresIntegrationTests' test
    if ($LASTEXITCODE -ne 0) { throw "Maven exited with $LASTEXITCODE" }
} finally {
    docker compose -p $project -f $base -f $overlay down --volumes
    if ($LASTEXITCODE -ne 0) { throw "Cleanup failed for $project using $overlay" }
    Remove-Item -LiteralPath $overlay
}
```

Both backends used fresh volumes. After Testcontainers cleanup and the project-scoped Compose teardown, all 17 pre-existing volumes retained their names, drivers, mountpoints and creation timestamps. Container and network inventories also matched the baseline.

## Reproduce the frozen subject

The [public4 tag](https://github.com/AliSajedifar/petclinic-cross-language-benchmark/tree/c0-v1.0.0-r1-public4) resolves to `326f164e65c97326537fb4b9832bf7f446c1bd00`. Its [publication manifest](../release/PUBLICATION_MANIFEST.json) inventories that revision and distinguishes public-layout checks from prior native runs. For a study tied to those file hashes, check out that revision in a separate directory. Historical Python verification used SQLAlchemy 2.0.52.

The current branch retains specification v1.0.0, the 20 cases, the seed and the qualified application symbols. The JavaScript test-script change updates one package-manifest hash in the current source scope. New checkout attributes keep benchmark inputs byte-stable on Windows. The Maven launcher resolves its distribution inside the configured user home. Record the actual Git commit with each new result.

## Source identity and exposure boundaries

The four [parser scopes](../benchmark/scopes/) admit only `CARRIER_FILE` and `RESOLUTION_CONTEXT` entries, with the stated content boundaries inside mixed files. Score qualified declarations. The additional authored context counts are 17 for Java, 7 for JavaScript, 11 for Go and 9 for Python, with a ceiling of 20 per language.

Keep the [correspondence mappings](../benchmark/mappings/) on the evaluator side. A parser should receive admitted source only. Passing an expected ID, seed value, answer, partition or target count into extraction would contaminate that comparison. External candidate annotations supply partial positive witnesses. Missing entries supply no negative labels.

Common graph projections, attribution, deduplication, framework/SQL normalization and field-level exposure controls need independent validation. Names, paths, comments, source text, hashes, labels and fixture values require an explicit exposure rule before export as method features. The historical experiment status and comparison conditions are in the [methodology](benchmark.md).
