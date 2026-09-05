# PetClinic — Go

This implementation uses net/http, html/template, database/sql,
and github.com/mattn/go-sqlite3. Templates and static assets are embedded.
Native tests use testing and net/http/httptest.
Shared purpose and versions are in the [root README](../README.md).

## Prerequisites and recorded environment

[go.mod](go.mod) declares `go 1.22.2`; this minimum module directive
is not the compiler used in the recorded verification.
The recorded environment used Go 1.26.5 on Windows amd64 and Clang 23.1.0
from LLVM-MinGW, with the UCRT x86_64 target and `CGO_ENABLED=1`.
The pinned SQLite driver is go-sqlite3 v1.14.50.

The driver requires CGO and a working C compiler for the selected target.
Set `CGO_ENABLED=1`; if discovery requires it, set `CC` to the existing compatible
compiler executable and include its tool directory on PATH.
This is not a pure-Go SQLite build. Other compilers/platforms are unverified here.

## Install dependencies

From `petclinic-go/`, with the intended Go and C compiler selected:

```text
go mod download
go mod verify
```

The existing `go.mod` and [go.sum](go.sum) define dependency inputs.
Do not disable checksum verification as general installation guidance.
Publication validation reuses recorded caches without installing tools,
changing versions, or downloading dependencies.

## Seed and reset

From `petclinic-go/`:

```text
go run ./cmd/seed
```

This creates the schema as needed and transactionally replaces canonical
rows, relations, and generated-ID state with the frozen seed.
Existing benchmark records in the selected database are destroyed.
Default SQLite path: `data/petclinic.db`, relative to the working directory.
`DATABASE_PATH` selects another file for both seed and server.
The database helper creates the necessary parent directories.

## Start

From `petclinic-go/`:

```text
go run .
```

Open `http://localhost:8002`. `PORT` overrides the default port.
The server binds `:<port>`, so it is not restricted to loopback.
Embedded templates/assets must remain present when compiling.
A plain cookie supports flash messages; there is no login or CSRF middleware.
These demo settings are not production deployment guidance.

## Complete selected build and test sequence

From `petclinic-go/`, with CGO and the recorded compiler environment configured:

```text
go mod verify
go build -mod=readonly ./...
go test -mod=readonly -count=1 -timeout=5m -json ./...
```

This covers all packages, twenty TC leaf cases, nine R1 supplementary leaf
cases, and existing native tests. Parent functions are not additional TC cases.
R1 recorded 27 passing top-level functions, no failures/skips, and successful
module verification/build. The
[publication manifest](../release/PUBLICATION_MANIFEST.json) reports new executions.

## Boundaries

The wired clock uses `2026-09-04T12:00:00Z` in UTC, not the current date.
Birth dates may equal the fixed date; Visit dates must be strictly later.
Connection pooling and the shared-cache in-memory DSN remain unchanged.
Concurrent-write guarantees are outside the canonical contract.
Project-controlled original material, including this port and its tests, is licensed
under [Apache-2.0](../LICENSE). Third-party components retain their respective terms;
see [provenance](../docs/PROVENANCE.md).
