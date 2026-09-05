const { Empty, mixNamedEntity } = require("./base");

class PetType extends mixNamedEntity(Empty) {
  constructor(row, database) {
    super();
    this._database = database || null;
    if (row) {
      this.id = row.id;
      this.name = row.name;
    }
  }

  static findAll(database) {
    const selectedDatabase = database || require("../db");
    return selectedDatabase
      .prepare("SELECT * FROM pet_types ORDER BY name, id")
      .all()
      .map((row) => new PetType(row, selectedDatabase));
  }

  static findById(id, database) {
    const selectedDatabase = database || require("../db");
    const row = selectedDatabase.prepare("SELECT * FROM pet_types WHERE id = ?").get(id);
    return row ? new PetType(row, selectedDatabase) : null;
  }
}

module.exports = PetType;
