const { Empty, mixNamedEntity } = require("./base");

class Specialty extends mixNamedEntity(Empty) {
  constructor(row, database) {
    super();
    this._database = database || null;
    if (row) {
      this.id = row.id;
      this.name = row.name;
    }
  }

  static findById(id, database) {
    const selectedDatabase = database || require("../db");
    const row = selectedDatabase.prepare("SELECT * FROM specialties WHERE id = ?").get(id);
    return row ? new Specialty(row, selectedDatabase) : null;
  }
}

module.exports = Specialty;
