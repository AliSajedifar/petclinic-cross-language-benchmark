const { Empty, mixPerson } = require("./base");
const Pet = require("./Pet");
const { asciiFold } = require("../validators");

function databaseFor(owner) {
  return owner._database || require("../db");
}

class Owner extends mixPerson(Empty) {
  constructor(row, database) {
    super();
    this._database = database || null;
    this._pets = null;
    if (row) {
      this.id = row.id;
      this.firstName = row.firstName === undefined ? row.first_name : row.firstName;
      this.lastName = row.lastName === undefined ? row.last_name : row.lastName;
      this.address = row.address;
      this.city = row.city;
      this.telephone = row.telephone;
    }
  }

  get pets() {
    if (this._pets === null) {
      const database = databaseFor(this);
      this._pets = database
        .prepare("SELECT * FROM pets WHERE owner_id = ? ORDER BY name, id")
        .all(this.id)
        .map((row) => new Pet(row, database));
    }
    return this._pets;
  }

  addPet(pet) {
    if (pet.isNew) {
      pet.ownerId = this.id;
      this.pets;
      this._pets.push(pet);
    }
  }

  getPet(name, ignoreNew = false) {
    const foldedName = asciiFold(name);
    for (const pet of this.pets) {
      if (pet.name && asciiFold(pet.name) === foldedName) {
        if (!ignoreNew || !pet.isNew) return pet;
      }
    }
    return null;
  }

  getPetById(petId) {
    for (const pet of this.pets) {
      if (!pet.isNew && pet.id === petId) return pet;
    }
    return null;
  }

  addVisit(petId, visit) {
    if (petId === null || petId === undefined) throw new Error("Pet identifier is required");
    if (!visit) throw new Error("Visit is required");
    const pet = this.getPetById(petId);
    if (!pet) throw new Error("Pet does not belong to owner");
    pet.addVisit(visit);
  }

  save() {
    const database = databaseFor(this);
    if (this.isNew) {
      const info = database
        .prepare(
          "INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)"
        )
        .run(this.firstName, this.lastName, this.address, this.city, this.telephone);
      this.id = Number(info.lastInsertRowid);
    } else {
      database
        .prepare(
          "UPDATE owners SET first_name = ?, last_name = ?, address = ?, city = ?, telephone = ? WHERE id = ?"
        )
        .run(this.firstName, this.lastName, this.address, this.city, this.telephone, this.id);
    }
    return this;
  }

  static findById(id, database) {
    const selectedDatabase = database || require("../db");
    const row = selectedDatabase.prepare("SELECT * FROM owners WHERE id = ?").get(id);
    return row ? new Owner(row, selectedDatabase) : null;
  }

  static findByLastNameStartingWith(lastName, page, pageSize, database) {
    const selectedDatabase = database || require("../db");
    const owners = selectedDatabase
      .prepare("SELECT * FROM owners ORDER BY last_name, first_name, id")
      .all()
      .map((row) => new Owner(row, selectedDatabase))
      .filter((owner) => asciiFold(owner.lastName).startsWith(asciiFold(lastName)));
    return { items: owners.slice((page - 1) * pageSize, page * pageSize), total: owners.length };
  }

  static findAll(page, pageSize, database) {
    return Owner.findByLastNameStartingWith("", page, pageSize, database);
  }
}

module.exports = Owner;
