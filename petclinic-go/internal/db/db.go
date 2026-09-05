package db

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

const schema = `
CREATE TABLE IF NOT EXISTS pet_types (
	id   INTEGER PRIMARY KEY AUTOINCREMENT,
	name VARCHAR(80) NOT NULL,
	UNIQUE(name)
);

CREATE TABLE IF NOT EXISTS specialties (
	id   INTEGER PRIMARY KEY AUTOINCREMENT,
	name VARCHAR(80) NOT NULL,
	UNIQUE(name)
);

CREATE TABLE IF NOT EXISTS vets (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	first_name VARCHAR(30) NOT NULL,
	last_name  VARCHAR(30) NOT NULL
);

CREATE TABLE IF NOT EXISTS vet_specialties (
	vet_id       INTEGER NOT NULL REFERENCES vets(id),
	specialty_id INTEGER NOT NULL REFERENCES specialties(id),
	PRIMARY KEY (vet_id, specialty_id)
);

CREATE TABLE IF NOT EXISTS owners (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	first_name VARCHAR(30) NOT NULL,
	last_name  VARCHAR(30) NOT NULL,
	address    VARCHAR(255) NOT NULL,
	city       VARCHAR(80) NOT NULL,
	telephone  VARCHAR(20) NOT NULL
);

CREATE TABLE IF NOT EXISTS pets (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	name       VARCHAR(80) NOT NULL,
	birth_date DATE NOT NULL,
	type_id    INTEGER NOT NULL REFERENCES pet_types(id),
	owner_id   INTEGER NOT NULL REFERENCES owners(id),
	UNIQUE(owner_id, name)
);

CREATE TABLE IF NOT EXISTS visits (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	visit_date  DATE NOT NULL,
	description VARCHAR(255) NOT NULL,
	pet_id      INTEGER NOT NULL REFERENCES pets(id)
);

CREATE INDEX IF NOT EXISTS idx_owners_last_name ON owners(last_name);
CREATE INDEX IF NOT EXISTS idx_pets_owner_id ON pets(owner_id);
`

// Open creates (if needed) and opens the sqlite database at path, applying
// the schema above. Pass ":memory:" for an isolated in-memory database (used
// by tests).
func Open(path string) (*sql.DB, error) {
	dsn := path + "?_foreign_keys=on&_busy_timeout=5000"
	if path == ":memory:" {
		// Plain ":memory:" gives EACH connection its own separate, empty
		// database - fatal here since the pool below opens multiple
		// connections. A shared-cache DSN makes all connections in this
		// *sql.DB see the same in-memory database.
		dsn = "file::memory:?mode=memory&cache=shared&_foreign_keys=on&_busy_timeout=5000"
	} else {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, err
		}
	}
	database, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}
	// Several repository functions run a nested query per row while an outer
	// Rows cursor is still open (e.g. loading each owner's pets while
	// iterating the owners result set). That nested query needs a second
	// connection from the pool - with MaxOpenConns(1) it would block forever
	// waiting for a connection the still-open outer query is holding. SQLite
	// handles multiple concurrent READERS fine in its default journal mode
	// (only writers are serialized, via the busy_timeout above), so a modest
	// pool size here is safe.
	database.SetMaxOpenConns(10)

	if _, err := database.Exec(schema); err != nil {
		database.Close()
		return nil, err
	}
	return database, nil
}
