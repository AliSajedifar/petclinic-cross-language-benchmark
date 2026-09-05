# Reproducibility

Use the implementation instructions linked from the [root README](../README.md).
The [publication manifest](../release/PUBLICATION_MANIFEST.json) records current
layout validation separately from prior native results; raw execution logs are external.
The public4 layout preserves production source, dependencies, test assertions,
and specification semantics.

Selected conditions use Maven/H2 on Temurin 21, Python 3.11.9 with SQLite,
Node 22.23.2 with native better-sqlite3, and Go 1.26.5 with CGO/Clang 23.1.0.
Language READMEs list exact recorded packages and complete commands.
Minimum version requirements do not mean minimum runtimes were tested.
Native results precede this layout change and are retained on unchanged executable inputs.
OS-enforced archive read denial was not tested; no hermetic execution is claimed.

Keep the four implementation roots and active `benchmark/` paths together.
Seed commands replace canonical data: use disposable local databases.
The fixed clock is `2026-09-04T12:00:00Z`; outcomes do not track today's date.
Keep native tests, contract suites, helpers, and independent expected-data oracles.
There are twenty canonical TC identities per language; supplementary regressions
and Java compatibility checks retain separate counts.

## Source identity and exposure boundaries

Specification and contract hashes are recorded in the publication manifest.
Relocation changes only declared file references; YAML data and scalar types are preserved.
Every public file except the publication manifest itself has an inventory hash.
Application source, tests, dependencies, and native symbol identities retain their verified bytes.
Historical manifests remain external lineage evidence and are not runtime inputs.

Parser admission uses four JSON files in
`benchmark/scopes/`, relative to the repository root.
Only `CARRIER_FILE` and `RESOLUTION_CONTEXT` records admit source.
`EXCLUDED` records explain boundaries and never admit files.
Apply symbol/content boundaries within mixed files; context is unscored.
Context counts are Java 17, Python 9, JavaScript 7, and Go 11.
The ceiling is twenty additional authored context files per language.

Mappings in `benchmark/mappings/` are evaluator-only correspondence.
Do not give a parser canonical IDs, mappings, candidate answers, fixture/test
expectations, relation requirements, partitions, or expected counts as configuration.
External candidates are LLM-assisted and lack human review.
They are partial positive references; missing annotations are not negative labels.

Future method exports default to deny. Opaque joins and approved structural facts
need independent validation. Names, comments/docstrings, source text, paths, hashes,
scoring labels, fixture values, and candidate payloads are not implicitly features.
Keep executable annotations/ORM/SQL metadata for native resolution;
field-level exposure enforcement needs separate validation.
D1–D5 derivations, ownership, deduplication, framework normalization, and weights
remain proposals requiring review. No projected graph or method input is supplied.

The subject is available for bounded parser engineering.
Candidate annotations are not human-validated; parser validity is `NOT_ASSESSED`;
the final experiment is `NOT_AUTHORIZED`.
