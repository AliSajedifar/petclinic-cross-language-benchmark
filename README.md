# PetClinic Cross-Language

Four implementations of a controlled PetClinic subject are supplied here:
Java, Python, JavaScript CommonJS, and Go.
Each is a single application with server-rendered pages and native persistence.
The shared contract defines a bounded core for cross-language calibration.

The purpose is to study implementation sensitivity under a common specification.
Frameworks, persistence mechanisms, and surrounding source structures differ.
This single subject does not isolate a pure programming-language effect.

## Version and status

| Item | Value |
|---|---|
| Specification | `v1.0.0` |
| Parent implementation | `c0-v1.0.0-r1` |
| Distribution | `c0-v1.0.0-r1-public4` |
| Application corrections R-01–R-04 | Closed in the parent implementation |
| Candidate annotation human review | `NOT_PERFORMED` |
| Parser validity | `NOT_ASSESSED` |
| Final decomposition experiment | `NOT_AUTHORIZED` |

Public documentation and file selection differ from R1.
Application behavior, test assertions, dependencies, and specification semantics are preserved.
The benchmark files use the public layout; required notices and test formatting are retained.
The distribution as a whole is not byte-identical to R1.
The [publication manifest](release/PUBLICATION_MANIFEST.json) records lineage,
file hashes, current validation, and retained limitations.
Project-controlled original material is licensed under [Apache-2.0](LICENSE).
Third-party components retain their respective licenses and notices; see
[provenance and licensing](docs/PROVENANCE.md).

## Repository layout

| Path | Contents |
|---|---|
| `petclinic-java/` | Spring Boot, JPA, Thymeleaf, selected H2 condition |
| `petclinic-python/` | Flask, SQLAlchemy, Jinja2, SQLite |
| `petclinic-js/` | Node.js, CommonJS, Express, EJS, native SQLite |
| `petclinic-go/` | Go, net/http, database/sql, templates, native SQLite |
| `benchmark/` | Authoritative specification and contract |
| `benchmark/mappings/` | Evaluator correspondence mappings |
| `benchmark/scopes/` | Parser source allowlists |
| `docs/` | Benchmark methodology, reproducibility, and provenance |
| `release/` | Publication inventory and validation summary |

Native implementation roots and package paths are preserved.
Historical research material is stored separately and is not an application dependency.
Regenerable caches, build outputs, and temporary databases are omitted.

## Installation, startup, and tests

Use each implementation's instructions from its own working directory.
Declared prerequisites and recorded tested environments are distinguished there.

| Implementation | Instructions | Default port |
|---|---|---:|
| Java | [Install, run, reset, test](petclinic-java/README.md) | 8080 |
| Python | [Install, run, reset, test](petclinic-python/README.md) | 8000 |
| JavaScript CommonJS | [Install, run, reset, test](petclinic-js/README.md) | 8001 |
| Go | [Install, run, reset, test](petclinic-go/README.md) | 8002 |

Seed/reset commands replace the selected database's benchmark rows.
Use disposable local databases and read the reset instructions first.
Python's ordinary startup enables CSRF; explicit C0 startup selects a separate
configuration class. No C0 environment toggle exists in the application.
JavaScript's complete native sequence includes a file omitted by `npm test`.
Java verification selects Maven/H2; MySQL/Docker skips are separate from TC cases.

## Authoritative contract

The [core specification](benchmark/specification.yaml) and
[twenty-case contract](benchmark/contract.yaml) define the subject.
[Benchmark methodology](docs/benchmark.md) describes the C0 boundary and selected conditions.
The [publication manifest](release/PUBLICATION_MANIFEST.json) records current artifact hashes.
Java is one implementation and a behavioral baseline, not the neutral oracle.

There are ten scored identities: six domain carriers and four service carriers.

| Domain identities | Service identities |
|---|---|
| Owner, Pet, PetType | OwnerService, PetService |
| Visit, Vet, Specialty | VisitService, VetService |

The eight canonical operations are `searchOwners`, `getOwner`, `createOwner`,
`updateOwner`, `createPet`, `updatePet`, `createVisit`, and `listVets`.
Native method spellings are preserved and joined through explicit mappings.
There are 22 canonical domain fields per language. Native relations may represent
relationship values without adding artificial scalar fields.

Thirteen conceptual requirements constrain relationships and source witnesses.
They are not a forced thirteen-edge graph or a raw-edge quota.
Additional native relationships must not be suppressed to force graph equality.
The four service carriers do not define four intended microservices.
No target partition or service count has been selected.

## Scored identities and wider parser context

A carrier file may also contain unscored traits, helpers, or infrastructure.
Scoring belongs to qualified native declarations, not entire files.
BaseEntity, NamedEntity, Person, repositories, routes, controllers, templates,
tests, and seed programs are outside the ten scored identities.
Some supporting files remain available as bounded source-resolution context.
Each language uses fewer than twenty additional authored context files.

A parser receives only its admitted source files and stated content boundaries.
Mappings are evaluator correspondence, not parser extraction input.
Specification answers, candidate annotations, test expectations, and seed values
must not become parser configuration or decomposition features.
Source comments, names, paths, and framework metadata need separate exposure rules;
file exclusion alone does not validate downstream feature handling.
See [reproducibility and exposure boundaries](docs/REPRODUCIBILITY.md).

## Evidence and limitations

R1 established bounded application contract conformance and closed R-01–R-04.
The publication manifest separates historical evidence from new executions.
Each language has twenty canonical TC identities; supplementary regressions
are counted separately and do not increase that canonical case count.
Passing finite tests does not prove universal equivalence across all inputs.

Candidate annotations exist in the external research archive.
Their authorship is `LLM_ASSISTED`; human review is `NOT_PERFORMED`.
They are not validated public ground truth or evidence of parser correctness.
They contain partial positive witnesses, not an exhaustive native graph.
Missing annotations are not negative reference labels.

The subject is available for bounded parser engineering and candidate review.
Independent extraction, D1–D5 projections, attribution, deduplication,
framework/SQL normalization, and exposure enforcement remain unvalidated.
Parser validity is `NOT_ASSESSED`; the final experiment is `NOT_AUTHORIZED`.
No parser, common graph, feature export, or decomposition result is delivered here.

## Local and research use

Controlled clocks use `2026-09-04T12:00:00Z` and date `2026-09-04` in UTC.
Pet birth dates may equal that date; Visit dates must be strictly later.
These rules do not advance with the computer's current date.
Free text uses specified ASCII trimming/case behavior, not Unicode normalization.
Phone numbers require exactly ten ASCII digits.
Owner/Pet membership is resolved before disclosure, validation, or mutation.
Missing resources and mismatched membership map to HTTP 404.

Demo settings and benchmark profiles are not production deployment guidance.
The applications lack production access control and may bind beyond loopback.
Python's supplied runner enables debug mode. Use disposable sample records;
do not expose demo servers publicly or use real clinical data.
Alternate databases, builds, operating systems, and concurrency guarantees are
outside the selected verification unless explicitly recorded as tested.

## Licensing and provenance

Project-controlled original Python, JavaScript, Go, test, benchmark, and documentation
material is licensed under [Apache-2.0](LICENSE), within the rights the team may license.
[PROVENANCE.md](docs/PROVENANCE.md) records the scope and unknown exact Java ancestry.
The Java [Apache 2.0 license](petclinic-java/LICENSE.txt), copyrights, and author notices
remain in place. Bundled components retain their original terms, including the MIT
and OFL licenses identified in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
