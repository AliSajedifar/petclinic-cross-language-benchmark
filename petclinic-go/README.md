# Run PetClinic in Go

The Go application uses `net/http`, embedded HTML templates and static assets, and `database/sql` with the native go-sqlite3 driver. Start in `petclinic-go/` with PowerShell on Windows x64. [go.mod](go.mod) declares Go 1.22.2 and pins go-sqlite3 v1.14.50. [go.sum](go.sum) supplies its checksums.

## Install and build

The verified combination is [Go 1.26.5](https://go.dev/dl/go1.26.5.windows-amd64.zip) and [LLVM-MinGW 20260826, UCRT x86_64](https://github.com/mstorsjo/llvm-mingw/releases/tag/20260826). Put the extracted Go and LLVM-MinGW `bin` directories on PATH in the current terminal. SQLite requires a C compiler targeting Windows amd64. Selecting the compiler by executable name works with spaces in its installation path.

```powershell
go version
clang-23 --version
$env:CGO_ENABLED = '1'
$env:CC = 'clang-23'
go mod download
go mod verify
go build -mod=readonly -o petclinic-go.exe .
```

## Seed and start

Choose a disposable SQLite file and keep the same terminal for both programs.

```powershell
$dbFile = Join-Path ([IO.Path]::GetTempPath()) ('petclinic-go-' + [guid]::NewGuid() + '.db')
$env:DATABASE_PATH = $dbFile
go run ./cmd/seed
.\petclinic-go.exe
```

Open [the seeded owner search](http://localhost:8002/owners?lastName=Fran). George Franklin's detail page includes Leo. Stop with Ctrl+C. `PORT` overrides 8002. The listener binds to all interfaces. Use sample data on a local development machine.

[db.Open](internal/db/db.go) creates the parent directory and missing tables. [seed.Reset](internal/seed/fixture.go) replaces fixture rows and sequence state in one transaction. With no `DATABASE_PATH`, seed and server use `data/petclinic.db` relative to their working directory. The compiled server carries its templates and assets.

## Test and clean up

The first command selects 20 contract subtests. The second runs the full package suite, including HTTP handlers and the supplementary cases. Tests use the standard testing package and httptest.

```powershell
go test -mod=readonly -count=1 -run '^TestControlledCoreContractV1$' .
go test -mod=readonly -count=1 -timeout=5m -json ./...
```

After stopping the server, remove the file created by this quickstart.

```powershell
Remove-Item -LiteralPath $dbFile
Remove-Item Env:DATABASE_PATH
```

[Project overview](../README.md) · [Developer guide](../docs/DEVELOPMENT.md) · [License and provenance](../docs/PROVENANCE.md)
