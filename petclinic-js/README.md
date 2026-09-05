# PetClinic — JavaScript CommonJS

This implementation uses Node.js, CommonJS, Express, EJS,
express-session, and better-sqlite3. Tests use node:test and supertest.
It is JavaScript CommonJS, not TypeScript.
Shared purpose and versions are in the [root README](../README.md).

## Prerequisites and recorded environment

`package.json` does not declare a Node engine range.
Recorded verification used Node 22.23.2, npm 10.9.8, Windows x64,
module ABI 127, Express 4.22.2, better-sqlite3 11.10.0, and supertest 7.2.2.
The matching native SQLite binding was loaded and used in that environment.
A different Node major/ABI may require a different native binary.
Do not assume the recorded binding works with an arbitrary newer Node runtime.
If no compatible binary is available, better-sqlite3 needs its native build
prerequisites; packaging did not install or verify an alternate native build setup.

## Install

From `petclinic-js/`, with the intended Node/npm installation:

```text
npm ci
```

This uses [package.json](package.json) and [package-lock.json](package-lock.json).
Keep development dependencies installed for supertest and the complete test suite.
The manifest uses dependency ranges; the lockfile records resolved versions.
Publication validation reuses the recorded native dependency cache without upgrades.

## Seed and reset

From `petclinic-js/`:

```text
npm run seed
```

This creates the schema as needed, then transactionally replaces all canonical
rows and SQLite generated-ID state with the frozen seed.
Existing records in the selected database are destroyed.
The default database is `data/petclinic.db` under this implementation.
`DATABASE_PATH` overrides the file; create its parent directory if needed.
Use the same selected database for the seed command and server.

## Start

From `petclinic-js/`:

```text
npm start
```

This runs `node server.js`. Open `http://localhost:8001`.
`PORT` overrides the default; the listener does not explicitly restrict its host.
`SECRET_KEY` overrides the demo session key in `src/app.js`.
Sessions support flash messages. There is no authentication or CSRF protection.
These are disposable local/research settings, not production deployment guidance.

## Complete selected test sequence

From `petclinic-js/`, with the recorded compatible native environment:

```text
node --test tests/test_owners.js tests/test_vets.js tests/contract_c0.test.js tests/native_contract_c0.test.js
```

The four-file sequence is required for selected native coverage.
`npm test` currently omits `tests/native_contract_c0.test.js`.
`npm run test:contract` runs only dependency-free contract tests.
Neither shorter command alone establishes native SQLite/HTTP conformance.
Package scripts stay unchanged to preserve the parent dependency manifest.

The full sequence includes twenty native TC cases, twenty dependency-free TC
executions, nine R1 supplementary checks, and 25 existing tests.
There are still twenty canonical TC identities, not forty or forty-nine.
R1 recorded 74 passes with no skips; the
[publication manifest](../release/PUBLICATION_MANIFEST.json) reports new executions.
Both TC-18 paths retain the independent test-only
[authoritative seed oracle](tests/support/authoritative_seed_v1.json).
MemoryStore is supplementary; native tests use real better-sqlite3.

## Boundaries

The clock is fixed at `2026-09-04T12:00:00Z` in UTC.
Birth dates may equal the fixed date; Visit dates must be strictly later.
Missing resources and Owner/Pet membership mismatches return HTTP 404.
No alternate Node ABI or universal input equivalence is established here.
Project-controlled original material, including this port and its tests, is licensed
under [Apache-2.0](../LICENSE). Third-party components retain their respective terms;
see [provenance](../docs/PROVENANCE.md).
