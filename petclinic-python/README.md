# Run PetClinic in Python

Start in `petclinic-python/` with PowerShell and CPython 3.11.9. Flask serves the forms, Flask-SQLAlchemy persists the models to SQLite and Jinja renders the pages. The project pins six direct packages in [requirements.txt](requirements.txt). It has no transitive lockfile or declared minimum Python version.

## Install and seed

Use a fresh virtual environment. Calling its interpreter directly also works in shells that restrict activation scripts.

```powershell
py -3.11 -m venv .venv
.\.venv\Scripts\python.exe -m pip install -r requirements.txt
.\.venv\Scripts\python.exe -m pip check
```

Set an absolute SQLite URL **before** the seed or server imports the configuration. This example selects a new file in the system temp directory. Keep this terminal open for startup and cleanup.

```powershell
$dbFile = Join-Path ([IO.Path]::GetTempPath()) ('petclinic-python-' + [guid]::NewGuid() + '.db')
$env:DATABASE_URL = 'sqlite:///' + $dbFile.Replace('\', '/')
.\.venv\Scripts\python.exe seed.py
```

The app creates missing tables from its ORM models. Seeding replaces the seven fixture tables/relations in one transaction. Without `DATABASE_URL`, the app uses `data/petclinic.db` under this implementation. `SECRET_KEY` overrides the demo session key.

## Start

For ordinary browser use, start the Flask factory on loopback with CSRF protection.

```powershell
.\.venv\Scripts\python.exe -m flask --app app:create_app run --host 127.0.0.1 --port 8000
```

Open [the seeded owner search](http://127.0.0.1:8000/owners?lastName=Fran). George Franklin's detail page includes Leo. Stop with Ctrl+C. For a controlled comparison with tokenless writes, use the same database and terminal and explicitly select `ControlledC0Config`.

```powershell
.\.venv\Scripts\python.exe -c "from app import create_app; from app.config import ControlledC0Config; create_app(ControlledC0Config).run(host='127.0.0.1', port=8000)"
```

The configuration class selects C0 at startup. The separate `run.py` entry point uses the ordinary configuration with debug mode enabled and listens on all interfaces.

## Test and clean up

The first command runs the 20 contract cases. The second adds the application, readiness and security-profile tests. Each uses disposable test databases.

```powershell
.\.venv\Scripts\python.exe -m pytest tests/test_contract_v1.py -q -p no:cacheprovider
.\.venv\Scripts\python.exe -m pytest tests -q -p no:cacheprovider
```

After stopping the server, remove the file created by this quickstart.

```powershell
Remove-Item -LiteralPath $dbFile
Remove-Item Env:DATABASE_URL
```

[Project overview](../README.md) · [Developer guide](../docs/DEVELOPMENT.md) · [License and provenance](../docs/PROVENANCE.md)
