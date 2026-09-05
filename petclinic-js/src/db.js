const path = require("path");
const fs = require("fs");
const Database = require("better-sqlite3");

const DATA_DIR = path.join(__dirname, "..", "data");
const DB_PATH = process.env.DATABASE_PATH || path.join(DATA_DIR, "petclinic.db");

if (!fs.existsSync(DATA_DIR)) {
  fs.mkdirSync(DATA_DIR, { recursive: true });
}

const db = new Database(DB_PATH);
db.pragma("foreign_keys = ON");

// Mirrors Java's db/h2/schema.sql
db.exec(`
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
`);

module.exports = db;
