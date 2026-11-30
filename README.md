# PetClinic Cross-Language Benchmark

The microservice-decomposition study used these four PetClinic monoliths as cross-language experimental subjects. They implement the same clinic workflows in Java, JavaScript, Go and Python. A shared fixture and a 20-case behavioral contract let researchers trace an operation such as registering a pet from a web form through a service to stored data. Explicit mappings identify corresponding source declarations across stacks.

## Run an application

Clone this repository and open a terminal in the implementation directory you choose. Each Windows PowerShell quickstart covers installation, disposable data, startup, a seeded owner search, tests and shutdown. **Start with Python** for a virtual-environment setup, or **Java** to run the Spring PetClinic-derived implementation with an in-memory database.

| Quickstart | Stack | Verified runtime | Port |
|---|---|---|---:|
| [Java](petclinic-java/README.md) | Spring Boot 4.1.0, Spring MVC, Thymeleaf, JPA/Hibernate, H2 | Temurin 21, Maven wrapper 3.9.16 | 8080 |
| [JavaScript](petclinic-js/README.md) | CommonJS, Express, EJS, better-sqlite3 | Node 22.23.2, npm 10.9.8 | 8001 |
| [Go](petclinic-go/README.md) | net/http, html/template, database/sql, go-sqlite3 | Go 1.26.5, CGO, LLVM-MinGW Clang 23.1 | 8002 |
| [Python](petclinic-python/README.md) | Flask, Jinja, Flask-SQLAlchemy, SQLite | CPython 3.11.9 | 8000 |

Java loads SQL at startup. Each SQLite guide points the seed command and server at the same fresh file. Search for `Fran` to open George Franklin's record and see Leo, or search for `Dav` to see both Davis owners. Use sample records and local development settings.

## What corresponds across languages?

The [specification](benchmark/specification.yaml) defines six domain entities (Owner, Pet, PetType, Visit, Vet and Specialty) and four application services. The [contract](benchmark/contract.yaml) defines the expected results. The [language mappings](benchmark/mappings/) identify native classes, structs, fields and methods.

| Workflow implemented in all four | Canonical operations | Evidence to inspect |
|---|---|---|
| Find an owner, open a record, register or edit an owner | `searchOwners`, `getOwner`, `createOwner`, `updateOwner` | TC-01–07 cover prefix search, ordering, pagination, writes, validation and missing resources. TC-19 exercises a tokenless C0 form submission. |
| Register or edit an owner's pet | `createPet`, `updatePet` | TC-08–13 cover writes, owner membership, duplicate names, birth dates and pet types. |
| Record a visit for a pet | `createVisit` | TC-14–16 cover successful creation, the date boundary and mismatched ownership. |
| List veterinarians and their specialties | `listVets` | TC-17 checks the ordered JSON page, including nested specialties. |

TC-18 checks the complete fixture and repeat reset. TC-20 checks owner collection routing. The [verification results](docs/REPRODUCIBILITY.md) distinguish native suites from live application checks. To change a feature, follow an owner edit through each native stack in the [developer guide](docs/DEVELOPMENT.md).

## Scope and differences

- C0 fixes the clock at `2026-09-04T12:00:00Z`. A pet may be born on the fixed date. A new visit must be later. Text and telephone checks use the contract's ASCII rules.
- Java uses JPA and H2. The ports use SQLite through different persistence layers. Python's ordinary startup enables CSRF and its explicit C0 profile permits tokenless writes. The apps retain their own form field names, templates, queries and framework structure. This single subject measures implementation sensitivity across those combined choices.
- Scoring covers ten named declarations, 22 domain fields and eight operations. Thirteen conceptual relationship requirements allow multiple native representations. The service carriers do not prescribe a target partition. [Methodology](docs/benchmark.md)
- The [source scopes](benchmark/scopes/) define parser inputs. Mappings and test expectations belong to the evaluator. External candidate annotations have partial positive coverage and lack independent validation. The public4 application record assessed contract conformance and left parser validity and cross-language graph comparability unassessed. The study's downstream comparisons used separately selected source views and evidence.

## Related tools, citation and licenses

The [loss-aware parsers](https://github.com/AliSajedifar/loss-aware-parsers) provide language-specific extraction and native-output validation. The [Microservice Decomposition Benchmark](https://github.com/AliSajedifar/microservice-decomposition-benchmark) provides the decomposition-method and Baseline workflows. Use the [research artifact guide](https://github.com/AliSajedifar/microservice-decomposition-benchmark/blob/main/docs/RESEARCH_ARTIFACTS.md) to match a study result to its source snapshot, parser evidence and evaluation profile.

When reporting results, identify this software by repository URL, exact Git revision, specification version and selected runtime conditions. For the frozen public4 subject, use the [tagged source](https://github.com/AliSajedifar/petclinic-cross-language-benchmark/tree/c0-v1.0.0-r1-public4) at `326f164e65c97326537fb4b9832bf7f446c1bd00`. Its [publication manifest](release/PUBLICATION_MANIFEST.json) records the inventory and evidence for that revision.

[Apache License 2.0](LICENSE) covers project-controlled original material. The Java implementation derives from Spring PetClinic and retains its [Java license and notices](petclinic-java/LICENSE.txt). See [provenance](docs/PROVENANCE.md) and [third-party notices](THIRD_PARTY_NOTICES.md) for the scope of licensing and bundled asset terms.
