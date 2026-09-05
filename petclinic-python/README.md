# PetClinic — Python

This implementation uses Flask, Flask-SQLAlchemy, SQLAlchemy, Jinja2,
Flask-WTF/WTForms, and SQLite, with pytest for native and contract tests.
Shared purpose and benchmark versions are in the [root README](../README.md).

## Prerequisites and recorded environment

No formal minimum Python version is declared in project metadata.
The recorded environment used CPython 3.11.9 on Windows amd64, SQLite 3.45.1,
Flask 3.0.3, Flask-SQLAlchemy 3.1.1, Flask-WTF 1.2.1, WTForms 3.1.2,
email-validator 2.1.1, pytest 8.2.0, and SQLAlchemy 2.0.52.
The [requirements](requirements.txt) pin direct packages; transitive dependencies
are not fully locked. Other runtime versions are unverified here.

## Install

From `petclinic-python/`, using the intended interpreter:

```text
python -m venv .venv
```

Activate the environment using your shell's normal activation command, then run:

```text
python -m pip install -r requirements.txt
```

Publication validation reuses recorded dependencies without reinstalling them.

## Seed and reset

From `petclinic-python/`:

```text
python seed.py
```

This creates the schema as needed and transactionally replaces all seven canonical
tables/relations with frozen rows and IDs. Existing benchmark records are lost.
The default database is `data/petclinic.db` under this implementation root.
`DATABASE_URL` overrides the SQLAlchemy URI for both seed and application.
Alternate databases need their own drivers and are outside selected verification.

## Default startup: CSRF protected

From `petclinic-python/`:

```text
python run.py
```

Open `http://localhost:8000`. The runner binds `0.0.0.0:8000` with debug enabled.
Default `Config` enables CSRF and sets `CONTROLLED_C0_ENABLED=False`.
This ordinary demo startup is separate from tokenless C0 execution.

## Explicit C0 startup

After seeding, select the existing configuration class from `petclinic-python/`:

```text
python -c "from app import create_app; from app.config import ControlledC0Config; create_app(ControlledC0Config).run(host='127.0.0.1', port=8000)"
```

`ControlledC0Config` enables the C0 marker and disables CSRF for controlled writes.
There is no environment-variable switch selecting this configuration class.
`SECRET_KEY` overrides the named demo session key; keep local keys private.
This command uses the current factory/configuration API; it is not a claim
of an additional startup smoke test performed during publication packaging.

## Complete selected test sequence

From `petclinic-python/`, with the recorded interpreter and dependencies:

```text
python -m pytest tests -v --tb=short -p no:cacheprovider
```

This includes twenty TC cases, nine R1 supplementary regressions, twelve existing
app tests, and a separate default-security regression.
R1 recorded 42 passes with no skips; the
[publication manifest](../release/PUBLICATION_MANIFEST.json) records new executions.
Tests preserve independent expected rows and use disposable databases.

## Boundaries

Both configurations use `2026-09-04T12:00:00Z`, not the current date.
Birth dates may equal September 4; Visit dates must be later than September 4.
The benchmark profile and debug runner are local/research settings, not deployment guidance.
Project-controlled original material, including this port and its tests, is licensed
under [Apache-2.0](../LICENSE). Third-party components retain their respective terms;
see [provenance](../docs/PROVENANCE.md).
