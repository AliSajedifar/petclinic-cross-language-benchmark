const Owner = require("../models/Owner");
const Pet = require("../models/Pet");
const PetType = require("../models/PetType");
const Specialty = require("../models/Specialty");
const Vet = require("../models/Vet");

class SqliteStore {
  constructor(database) {
    this.database = database;
  }

  atomic(work) {
    return this.database.transaction(work)();
  }

  listOwners() {
    return this.database
      .prepare("SELECT * FROM owners")
      .all()
      .map((row) => new Owner(row, this.database));
  }

  findOwner(ownerId) {
    const row = this.database.prepare("SELECT * FROM owners WHERE id = ?").get(ownerId);
    return row ? new Owner(row, this.database) : null;
  }

  insertOwner(owner) {
    const info = this.database
      .prepare(
        "INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)"
      )
      .run(owner.firstName, owner.lastName, owner.address, owner.city, owner.telephone);
    owner.id = Number(info.lastInsertRowid);
    owner._database = this.database;
  }

  updateOwner(owner) {
    this.database
      .prepare(
        "UPDATE owners SET first_name = ?, last_name = ?, address = ?, city = ?, telephone = ? WHERE id = ?"
      )
      .run(owner.firstName, owner.lastName, owner.address, owner.city, owner.telephone, owner.id);
  }

  listPetTypes() {
    return this.database
      .prepare("SELECT * FROM pet_types ORDER BY name, id")
      .all()
      .map((row) => new PetType(row, this.database));
  }

  findPetType(petTypeId) {
    const row = this.database.prepare("SELECT * FROM pet_types WHERE id = ?").get(petTypeId);
    return row ? new PetType(row, this.database) : null;
  }

  listPetsForOwner(ownerId) {
    return this.database
      .prepare("SELECT * FROM pets WHERE owner_id = ? ORDER BY id")
      .all(ownerId)
      .map((row) => new Pet(row, this.database));
  }

  findPetForOwner(ownerId, petId) {
    const row = this.database
      .prepare("SELECT * FROM pets WHERE owner_id = ? AND id = ?")
      .get(ownerId, petId);
    return row ? new Pet(row, this.database) : null;
  }

  insertPet(pet) {
    const info = this.database
      .prepare("INSERT INTO pets (name, birth_date, type_id, owner_id) VALUES (?, ?, ?, ?)")
      .run(pet.name, pet.birthDate, pet.typeId, pet.ownerId);
    pet.id = Number(info.lastInsertRowid);
    pet._database = this.database;
  }

  updatePet(pet) {
    this.database
      .prepare("UPDATE pets SET name = ?, birth_date = ?, type_id = ? WHERE id = ? AND owner_id = ?")
      .run(pet.name, pet.birthDate, pet.typeId, pet.id, pet.ownerId);
  }

  insertVisit(visit) {
    const info = this.database
      .prepare("INSERT INTO visits (visit_date, description, pet_id) VALUES (?, ?, ?)")
      .run(visit.visitDate, visit.description, visit.petId);
    visit.id = Number(info.lastInsertRowid);
    visit._database = this.database;
  }

  listVets() {
    const specialties = this.database
      .prepare(
        `SELECT vs.vet_id, s.id, s.name
         FROM vet_specialties vs
         JOIN specialties s ON s.id = vs.specialty_id`
      )
      .all();
    const byVet = new Map();
    for (const row of specialties) {
      if (!byVet.has(row.vet_id)) byVet.set(row.vet_id, []);
      byVet.get(row.vet_id).push(new Specialty(row, this.database));
    }
    return this.database
      .prepare("SELECT * FROM vets")
      .all()
      .map((row) => {
        const vet = new Vet(row, this.database);
        vet._specialties = byVet.get(vet.id) || [];
        return vet;
      });
  }
}

module.exports = SqliteStore;
