const Owner = require("../../src/models/Owner");
const Pet = require("../../src/models/Pet");
const PetType = require("../../src/models/PetType");
const Specialty = require("../../src/models/Specialty");
const Vet = require("../../src/models/Vet");
const fixture = require("../../src/seedFixture");

function clone(value) {
  return JSON.parse(JSON.stringify(value));
}

function byId(left, right) {
  return left.id - right.id;
}

class MemoryStore {
  constructor() {
    this.reset();
  }

  reset() {
    this.state = clone(fixture);
    this.nextOwnerId = 11;
    this.nextPetId = 14;
    this.nextVisitId = 5;
  }

  atomic(work) {
    const before = clone(this.state);
    const ids = [this.nextOwnerId, this.nextPetId, this.nextVisitId];
    try {
      return work();
    } catch (error) {
      this.state = before;
      [this.nextOwnerId, this.nextPetId, this.nextVisitId] = ids;
      throw error;
    }
  }

  listOwners() {
    return this.state.owners.map((row) => new Owner(row));
  }

  findOwner(ownerId) {
    const row = this.state.owners.find((owner) => owner.id === ownerId);
    return row ? new Owner(row) : null;
  }

  insertOwner(owner) {
    owner.id = this.nextOwnerId++;
    this.state.owners.push({
      id: owner.id,
      firstName: owner.firstName,
      lastName: owner.lastName,
      address: owner.address,
      city: owner.city,
      telephone: owner.telephone,
    });
  }

  updateOwner(owner) {
    const index = this.state.owners.findIndex((row) => row.id === owner.id);
    this.state.owners[index] = {
      id: owner.id,
      firstName: owner.firstName,
      lastName: owner.lastName,
      address: owner.address,
      city: owner.city,
      telephone: owner.telephone,
    };
  }

  listPetTypes() {
    return this.state.petTypes.map((row) => new PetType(row));
  }

  findPetType(petTypeId) {
    const row = this.state.petTypes.find((petType) => petType.id === petTypeId);
    return row ? new PetType(row) : null;
  }

  listPetsForOwner(ownerId) {
    return this.state.pets
      .filter((pet) => pet.ownerId === ownerId)
      .map((row) => new Pet(row));
  }

  findPetForOwner(ownerId, petId) {
    const row = this.state.pets.find((pet) => pet.ownerId === ownerId && pet.id === petId);
    return row ? new Pet(row) : null;
  }

  insertPet(pet) {
    pet.id = this.nextPetId++;
    this.state.pets.push({
      id: pet.id,
      name: pet.name,
      birthDate: pet.birthDate,
      petTypeId: pet.typeId,
      ownerId: pet.ownerId,
    });
  }

  updatePet(pet) {
    const index = this.state.pets.findIndex(
      (row) => row.id === pet.id && row.ownerId === pet.ownerId
    );
    this.state.pets[index] = {
      id: pet.id,
      name: pet.name,
      birthDate: pet.birthDate,
      petTypeId: pet.typeId,
      ownerId: pet.ownerId,
    };
  }

  insertVisit(visit) {
    visit.id = this.nextVisitId++;
    this.state.visits.push({
      id: visit.id,
      petId: visit.petId,
      date: visit.visitDate,
      description: visit.description,
    });
  }

  listVets() {
    return this.state.vets.map((row) => {
      const vet = new Vet(row);
      const specialtyIds = this.state.vetSpecialties
        .filter((relation) => relation.vetId === vet.id)
        .map((relation) => relation.specialtyId);
      vet._specialties = this.state.specialties
        .filter((specialty) => specialtyIds.includes(specialty.id))
        .map((specialty) => new Specialty(specialty));
      return vet;
    });
  }

  canonicalState() {
    return {
      pet_types: clone(this.state.petTypes).sort(byId),
      specialties: clone(this.state.specialties).sort(byId),
      vets: clone(this.state.vets).sort(byId),
      vet_specialties: clone(this.state.vetSpecialties).sort(
        (left, right) => left.vetId - right.vetId || left.specialtyId - right.specialtyId
      ),
      owners: clone(this.state.owners).sort(byId),
      pets: clone(this.state.pets).sort(byId),
      visits: clone(this.state.visits).sort(byId),
    };
  }
}

module.exports = MemoryStore;
