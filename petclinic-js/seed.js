const fixture = require("./src/seedFixture");

function resetDatabase(database) {
  const reset = database.transaction(() => {
    database.exec(
      "DELETE FROM visits; DELETE FROM pets; DELETE FROM vet_specialties; " +
        "DELETE FROM vets; DELETE FROM owners; DELETE FROM specialties; " +
        "DELETE FROM pet_types; DELETE FROM sqlite_sequence;"
    );

    const insertPetType = database.prepare("INSERT INTO pet_types (id, name) VALUES (?, ?)");
    for (const row of fixture.petTypes) insertPetType.run(row.id, row.name);

    const insertSpecialty = database.prepare("INSERT INTO specialties (id, name) VALUES (?, ?)");
    for (const row of fixture.specialties) insertSpecialty.run(row.id, row.name);

    const insertVet = database.prepare(
      "INSERT INTO vets (id, first_name, last_name) VALUES (?, ?, ?)"
    );
    for (const row of fixture.vets) insertVet.run(row.id, row.firstName, row.lastName);

    const insertVetSpecialty = database.prepare(
      "INSERT INTO vet_specialties (vet_id, specialty_id) VALUES (?, ?)"
    );
    for (const row of fixture.vetSpecialties) {
      insertVetSpecialty.run(row.vetId, row.specialtyId);
    }

    const insertOwner = database.prepare(
      "INSERT INTO owners (id, first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?, ?)"
    );
    for (const row of fixture.owners) {
      insertOwner.run(
        row.id,
        row.firstName,
        row.lastName,
        row.address,
        row.city,
        row.telephone
      );
    }

    const insertPet = database.prepare(
      "INSERT INTO pets (id, name, birth_date, type_id, owner_id) VALUES (?, ?, ?, ?, ?)"
    );
    for (const row of fixture.pets) {
      insertPet.run(row.id, row.name, row.birthDate, row.petTypeId, row.ownerId);
    }

    const insertVisit = database.prepare(
      "INSERT INTO visits (id, visit_date, description, pet_id) VALUES (?, ?, ?, ?)"
    );
    for (const row of fixture.visits) {
      insertVisit.run(row.id, row.date, row.description, row.petId);
    }
  });
  reset();
}

if (require.main === module) {
  resetDatabase(require("./src/db"));
  console.log("Database reset to controlled C0-Core v1.0.0 seed.");
}

module.exports = resetDatabase;
