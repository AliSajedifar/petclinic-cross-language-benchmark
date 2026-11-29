# Benchmark methodology

This is a single-subject cross-language calibration subject for studying implementation
sensitivity under one language-neutral controlled PetClinic core. It does not isolate
a pure programming-language effect or establish language, framework, application,
or decomposition-method generality.

The [specification](../benchmark/specification.yaml) and
[twenty-case contract](../benchmark/contract.yaml) define version v1.0.0.
The implementation baseline is c0-v1.0.0-r1; the distribution is c0-v1.0.0-r1-public4.
Java is one implementation and a behavioral baseline, not the neutral oracle.
The supplied frozen snapshot is the provenance baseline; exact Java upstream
commit, tag, and acquisition ancestry remain unknown.

## C0 boundary and identities

C0-Core is the only primary condition. Its six domain identities are Owner, Pet,
PetType, Visit, Vet, and Specialty. Its four application-service identities are
OwnerService, PetService, VisitService, and VetService.
Each service has one named native carrier: a Java, Python, or JavaScript class,
or a Go struct with receiver methods. BaseEntity, NamedEntity, and Person are
unscored implementation traits.

The eight canonical operations are searchOwners, getOwner, createOwner, updateOwner,
createPet, updatePet, createVisit, and listVets. There are 22 canonical domain fields
and 13 conceptual relation requirements. Those requirements are not a raw-edge
quota; additional native relationships remain visible. The four service carriers
do not prescribe four microservices, a target partition, or a service count.

Native framework, persistence, relation, and helper representations may differ
while preserving the canonical identities, operations, results, and contract behavior.
Artificial Java-shaped framework classes are unnecessary. Configuration, routes,
handlers, controllers, repositories, templates, tests, documentation, build files,
security/session infrastructure, static assets, schema/seed carriers, and response
adapters are outside the scored identity universe.

## Selected conditions

The public4 verification used Java with Maven/H2 on Temurin 21, Python 3.11.9 with SQLite,
JavaScript CommonJS on Node 22.23.2 with native better-sqlite3, and Go 1.26.5
with CGO/Clang 23.1.0 and native SQLite. See the implementation READMEs for current
commands and the [reproducibility notes](REPRODUCIBILITY.md) for the verification conditions.
The fixed UTC instant is 2026-09-04T12:00:00Z and date is 2026-09-04.
Pet birth dates may equal that date; Visit dates must be strictly later.
Twenty canonical TC identities define conformance; supplementary regressions and
Java compatibility checks have separate counts. Independent expected-data oracles
remain test inputs. Finite conformance tests do not prove universal equivalence.

## Parser and experiment limitations

[Scopes](../benchmark/scopes/) admit source and bounded resolution context;
[mappings](../benchmark/mappings/) support evaluator alignment only.
Each language has at most twenty additional authored context files.
Mappings, specification answers, tests, seed values, and candidate annotations are
not parser-discovered facts or decomposition features. External candidate annotations
contain partial positive witnesses. They have no independent validation as reference labels.

Parser validity is NOT_ASSESSED; D1-D5 projections, exposure enforcement, attribution,
deduplication, and framework/SQL normalization remain unvalidated and unapproved.
The final experiment is NOT_AUTHORIZED; no parser or decomposition output is supplied.
Any eventual participating method must consume a validated common C0 graph without
lossy transformation or algorithm-changing adaptation. The prospective subset is
two or three conforming methods; no method is selected or executed.
Full-stack, oracle-experiment, method-native, TypeScript, and full-stack
decomposition comparisons are outside this condition.
Decomposition output does not revise the specification. Changes to entities,
operations, relations, fixtures, result rules, or contract meanings require a new
specification version. The public4 inventory describes the tagged source revision.
