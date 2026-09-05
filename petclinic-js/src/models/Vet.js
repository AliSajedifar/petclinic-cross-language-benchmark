const { Empty, mixPerson } = require("./base");
const Specialty = require("./Specialty");

function databaseFor(vet) {
  return vet._database || require("../db");
}

class Vet extends mixPerson(Empty) {
  constructor(row, database) {
    super();
    this._database = database || null;
    this._specialties = null;
    if (row) {
      this.id = row.id;
      this.firstName = row.firstName === undefined ? row.first_name : row.firstName;
      this.lastName = row.lastName === undefined ? row.last_name : row.lastName;
    }
  }

  get specialties() {
    if (this._specialties === null) {
      const database = databaseFor(this);
      this._specialties = database
        .prepare(
          `SELECT s.* FROM specialties s
           JOIN vet_specialties vs ON vs.specialty_id = s.id
           WHERE vs.vet_id = ? ORDER BY s.name, s.id`
        )
        .all(this.id)
        .map((row) => new Specialty(row, database));
    }
    return this._specialties;
  }

  getNrOfSpecialties() {
    return this.specialties.length;
  }

  static findAll(page, pageSize, database) {
    const selectedDatabase = database || require("../db");
    const total = selectedDatabase.prepare("SELECT COUNT(*) AS c FROM vets").get().c;
    const rows = selectedDatabase
      .prepare("SELECT * FROM vets ORDER BY last_name, first_name, id LIMIT ? OFFSET ?")
      .all(pageSize, (page - 1) * pageSize);
    return { items: rows.map((row) => new Vet(row, selectedDatabase)), total };
  }

  static findAllUnpaginated(database) {
    const selectedDatabase = database || require("../db");
    return selectedDatabase
      .prepare("SELECT * FROM vets ORDER BY last_name, first_name, id")
      .all()
      .map((row) => new Vet(row, selectedDatabase));
  }
}

module.exports = Vet;
