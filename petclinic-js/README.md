# Run PetClinic in JavaScript

Start in `petclinic-js/` with PowerShell on Windows x64. Use Node.js 22.23.2 and its npm 10.9.8 for the verified route. This CommonJS application uses Express, EJS, express-session and better-sqlite3. [package.json](package.json) declares dependency ranges and no Node engine range. [package-lock.json](package-lock.json) records the resolutions.

## Install and seed

```powershell
npm.cmd ci
```

Keep development dependencies installed for supertest. The SQLite addon must match the Node ABI and platform. The tested Node runtime uses ABI 127. If installation falls back to node-gyp, check the Node version and availability of the matching prebuilt binary. Compiling the addon locally requires a compatible C++ build toolchain.

Use a new SQLite filename under an existing directory. Keep this terminal open for startup and cleanup.

```powershell
$dbFile = Join-Path ([IO.Path]::GetTempPath()) ('petclinic-js-' + [guid]::NewGuid() + '.db')
$env:DATABASE_PATH = $dbFile
npm.cmd run seed
```

[Database initialization](src/db.js) creates missing tables. [The seed command](seed.js) replaces canonical rows, links and generated-ID state in one transaction. Without `DATABASE_PATH`, the app selects `data/petclinic.db` under this implementation.

## Start

```powershell
npm.cmd start
```

Open [the seeded owner search](http://localhost:8001/owners?lastName=Fran). George Franklin's detail page includes Leo. `server.js` listens on port 8001 by default and accepts `PORT`. The listener can accept connections beyond loopback. `SECRET_KEY` overrides the demo flash-session key. Use sample data on a local development machine.

## Test and clean up

```powershell
node --test tests/native_contract_c0.test.js
npm.cmd test
```

The first command exercises real SQLite and HTTP handlers. The default test script now includes all four suites, including those native cases. The dependency-free contract suite exercises service behavior with a memory store. They cover the same 20 case identities. TC-18 checks the seed against an [independent expected fixture](tests/support/authoritative_seed_v1.json).

Stop the server with Ctrl+C, then remove the quickstart database.

```powershell
Remove-Item -LiteralPath $dbFile
Remove-Item Env:DATABASE_PATH
```

[Project overview](../README.md) · [Developer guide](../docs/DEVELOPMENT.md) · [License and provenance](../docs/PROVENANCE.md)
