const { Empty, mixBaseEntity } = require("./base");

function databaseFor(visit) {
  return visit._database || require("../db");
}

class Visit extends mixBaseEntity(Empty) {
  constructor(row, database) {
    super();
    this._database = database || null;
    if (row) {
      this.id = row.id;
      this.visitDate = row.date === undefined ? row.visit_date : row.date;
      if (this.visitDate === undefined) this.visitDate = row.visitDate;
      this.description = row.description;
      this.petId = row.petId === undefined ? row.pet_id : row.petId;
    }
  }

  save() {
    const database = databaseFor(this);
    if (this.isNew) {
      const info = database
        .prepare("INSERT INTO visits (visit_date, description, pet_id) VALUES (?, ?, ?)")
        .run(this.visitDate, this.description, this.petId);
      this.id = Number(info.lastInsertRowid);
    } else {
      database
        .prepare("UPDATE visits SET visit_date = ?, description = ?, pet_id = ? WHERE id = ?")
        .run(this.visitDate, this.description, this.petId, this.id);
    }
    return this;
  }
}

module.exports = Visit;
