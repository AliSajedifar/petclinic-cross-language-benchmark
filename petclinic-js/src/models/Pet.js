const { Empty, mixNamedEntity } = require("./base");
const Visit = require("./Visit");
const PetType = require("./PetType");

function databaseFor(pet) {
  return pet._database || require("../db");
}

class Pet extends mixNamedEntity(Empty) {
  constructor(row, database) {
    super();
    this._database = database || null;
    this._visits = null;
    this._type = null;
    if (row) {
      this.id = row.id;
      this.name = row.name;
      this.birthDate = row.birthDate === undefined ? row.birth_date : row.birthDate;
      this.typeId = row.petTypeId === undefined ? row.type_id : row.petTypeId;
      if (this.typeId === undefined) this.typeId = row.typeId;
      this.ownerId = row.ownerId === undefined ? row.owner_id : row.ownerId;
    }
  }

  get visits() {
    if (this._visits === null) {
      const database = databaseFor(this);
      this._visits = database
        .prepare("SELECT * FROM visits WHERE pet_id = ? ORDER BY visit_date, id")
        .all(this.id)
        .map((row) => new Visit(row, database));
    }
    return this._visits;
  }

  addVisit(visit) {
    visit.petId = this.id;
    this.visits;
    this._visits.push(visit);
  }

  get type() {
    if (!this._type) this._type = PetType.findById(this.typeId, databaseFor(this));
    return this._type;
  }

  save() {
    const database = databaseFor(this);
    if (this.isNew) {
      const info = database
        .prepare("INSERT INTO pets (name, birth_date, type_id, owner_id) VALUES (?, ?, ?, ?)")
        .run(this.name, this.birthDate, this.typeId, this.ownerId);
      this.id = Number(info.lastInsertRowid);
    } else {
      database
        .prepare("UPDATE pets SET name = ?, birth_date = ?, type_id = ? WHERE id = ?")
        .run(this.name, this.birthDate, this.typeId, this.id);
    }
    return this;
  }

  static findById(id, database) {
    const selectedDatabase = database || require("../db");
    const row = selectedDatabase.prepare("SELECT * FROM pets WHERE id = ?").get(id);
    return row ? new Pet(row, selectedDatabase) : null;
  }
}

module.exports = Pet;
