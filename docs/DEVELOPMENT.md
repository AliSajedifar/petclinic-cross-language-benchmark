# Developing the four PetClinic implementations

Start with an operation in the [C0 contract](../benchmark/contract.yaml). Each case names its input, expected result and any state that must survive an unsuccessful request. Follow that operation through one native stack before comparing implementations. The request handlers translate form fields, services enforce the domain rules, and persistence supplies the records. Some contract cases exercise a service directly, while others also assert an HTTP result.

## Follow an owner edit from form to database

Paths below are relative to the linked implementation. The same sequence is a starting point for changing an existing feature.

| Implementation | Entry point and request | Domain logic and persistence | Where to make a corresponding edit |
|---|---|---|---|
| [Java](../petclinic-java/) | `PetClinicApplication.main` boots Spring. In the `org.springframework.samples.petclinic` package, `owner/OwnerController.java` binds the owner form and passes an `OwnerInput` to the service. | `application/OwnerService.updateOwner` loads an `owner/Owner` through `OwnerRepository` and calls `saveAndFlush`. Entities live in `owner/` and `vet/`, with shared types in `model/`. | Change service validation or the input record for a domain change. For a form change, follow the controller into `src/main/resources/templates/owners/createOrUpdateOwnerForm.html`. |
| [JavaScript](../petclinic-js/) | `server.js` calls `createApp` in `src/app.js`. `createOwnerHandlers` and `createOwnerRouter` in `src/routes/owners.js` bind form fields. | `src/services/OwnerService.js` calls the injected store. `src/persistence/SqliteStore.js` performs writes and transactions. Native entities live in `src/models/`. | Update the service and its input conversion. For a persistence change, cover the native store as well as the test memory store. The edit form lives in `src/views/owners/form.ejs`. |
| [Go](../petclinic-go/) | `main.go` embeds resources and wires the mux in `buildMux`. `OwnerHandlers.Update` in `internal/handlers/owners.go` converts form values. | `(*OwnerService).UpdateOwner` in `internal/services/owner_service.go` uses `db.FindOwnerByID` and `db.SaveOwner` from `internal/db/owner_repo.go`. Structs live in `internal/models/`. | Update the receiver method, then the handler or SQL repository when the change crosses that boundary. Rebuild to pick up changes to `templates/owners/form.html`. |
| [Python](../petclinic-python/) | `app.create_app` registers Flask blueprints. `edit_owner` in `app/routes/owners.py` converts posted fields and renders the WTForms form. | `OwnerService.update_owner` in `app/services/owner_service.py` validates and commits through its injected SQLAlchemy session. `app/models.py` defines the ORM entities. | Update the service and `app/services/inputs.py` as applicable. For a form change, inspect `app/forms.py` and `app/templates/owners/form.html`. |

The [native mappings](../benchmark/mappings/) join qualified service methods and domain fields to the canonical names. For example, an owner edit maps to `updateOwner` in Java and JavaScript, `UpdateOwner` in Go and `update_owner` in Python. Inspect the owner result and its persisted values in all four suites when changing shared validation. A view-only change can stay local.

## Configuration, schema and seed data

| Implementation | Configuration | Schema and fixture |
|---|---|---|
| Java | [Application properties](../petclinic-java/src/main/resources/application.properties) and `application/ControlledCoreConfiguration.java` | [H2 schema and data](../petclinic-java/src/main/resources/db/h2/) recreate the in-memory fixture at startup. JPA entities describe mappings. The retained database profiles have separate SQL scripts. |
| JavaScript | `server.js` selects the port, `src/app.js` the session key and `src/db.js` the database. | [Schema](../petclinic-js/src/db.js), [fixture rows](../petclinic-js/src/seedFixture.js) and [transactional reset](../petclinic-js/seed.js). |
| Go | `main.go` selects the port and database. `cmd/seed/main.go` reads the same database setting. | [SQL schema](../petclinic-go/internal/db/db.go) and [seed.Reset](../petclinic-go/internal/seed/fixture.go). The compiled seed and server use the same database helper. |
| Python | [Config and ControlledC0Config](../petclinic-python/app/config.py) select the URI, session secret and CSRF behavior. `app/clock.py` provides the fixed clock. | [ORM tables](../petclinic-python/app/models.py) are initialized by `db.create_all()`. [reset_to_frozen_seed](../petclinic-python/seed.py) resets rows and relations. |

The selected routes have no versioned migration runner. SQLite table creation leaves an existing table's layout intact. Try schema changes in a **new database** from the language quickstart. Compare rows, relations and generated-ID behavior against TC-18, including a second reset. An existing database that must retain data requires a separately designed migration. Keep test expectations independent of the production seed.

## Test a change

Run commands from the implementation directory with its quickstart environment active. The focused command in each guide runs the native contract. The broader command includes HTTP and supplementary cases.

| Guide | Contract witnesses | Broader tests |
|---|---|---|
| [Java](../petclinic-java/README.md) | `application/ControlledCoreContractTests.java` under `src/test/java/org/springframework/samples/petclinic/` | Maven also runs `ReadinessRegressionTests`, controller, persistence and integration tests. |
| [JavaScript](../petclinic-js/README.md) | `tests/native_contract_c0.test.js` uses better-sqlite3 and supertest. `tests/contract_c0.test.js` has the parallel memory-store cases. | `npm.cmd test` includes both suites plus `tests/test_owners.js` and `tests/test_vets.js`. |
| [Go](../petclinic-go/README.md) | `TestControlledCoreContractV1` in `contract_v1_test.go` dispatches cases in `contract_cases_a_test.go` and `contract_cases_b_test.go`. | `readiness_r1_test.go`, `main_test.go` and `vets_test.go` exercise further service and HTTP behavior. |
| [Python](../petclinic-python/README.md) | `tests/test_contract_v1.py` uses the seeded, disposable SQLAlchemy fixture in `tests/conftest.py`. | Pytest also discovers `test_readiness_r1.py`, owner/vet tests and `test_security_profiles.py`. |

For a Windows wrapper change, run [the wrapper regression](../petclinic-java/tests/windows-wrapper.ps1) from PowerShell with `MAVEN_USER_HOME` set to a fresh path containing a space. Repeat with the populated cache. It checks both the selected Maven version and propagation of a real Maven argument error. For a change to the JavaScript test script, confirm the native and memory-store TC cases both appear in the full run.

## Maintain a comparison or add a language

1. Use the [versioned specification](../benchmark/specification.yaml) for the clock, seed, eight operations, result categories, fields and relations. Record the commit, runtime, framework, database, startup profile and exact tests with the result. A change to fixture meaning, an operation, a relation or a result rule needs a new specification version.
2. Preserve the six domain carriers and four service carriers in each language's idiom. Check the [case definitions](../benchmark/contract.yaml) and native witnesses, including failed writes and owner/pet membership. Match the specified semantic results and ordering across interfaces.
3. Maintain [source admission](../benchmark/scopes/) separately from [evaluator correspondence](../benchmark/mappings/). Review qualified names, paths, hashes and in-file boundaries when source moves. Keep the additional authored resolution context within the twenty-file ceiling. The JavaScript scope tracks the current package manifest, whose test script is outside structural evidence.
4. A future port can live in a sibling implementation directory with its own build, wiring, storage and tests. Implement the 20 cases against its real persistence and HTTP interface, map its carriers/operations, and provide a bounded scope and a disposable quickstart. Record differences before including it in a comparison. Adding a port does not extend the historical four-language result.

Use the [tagged publication manifest](https://github.com/AliSajedifar/petclinic-cross-language-benchmark/blob/c0-v1.0.0-r1-public4/release/PUBLICATION_MANIFEST.json) for the public4 inventory and prior evidence. The [reproducibility notes](REPRODUCIBILITY.md) describe source exposure and the limits of downstream interpretation.
