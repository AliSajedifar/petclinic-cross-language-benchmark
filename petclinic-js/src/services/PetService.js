const Owner = require("../models/Owner");
const Pet = require("../models/Pet");
const PetType = require("../models/PetType");
const { asciiFold, normalizePetInput } = require("../validators");
const { ServiceResult } = require("./ServiceResult");

class PetService {
  constructor(store, clock) {
    this.store = store;
    this.clock = clock;
  }

  createPet(ownerId, input) {
    const owner = this.store.findOwner(ownerId);
    if (!owner || !(owner instanceof Owner)) return ServiceResult.notFound();
    const normalized = normalizePetInput(input, this.clock);
    if (normalized.field) return ServiceResult.validation(normalized.field);
    const petType = this.store.findPetType(normalized.value.petTypeId);
    if (!petType || !(petType instanceof PetType)) return ServiceResult.validation("petTypeId");
    const duplicate = this.store
      .listPetsForOwner(owner.id)
      .some((pet) => asciiFold(pet.name) === asciiFold(normalized.value.name));
    if (duplicate) return ServiceResult.conflict("name");
    const pet = new Pet({
      name: normalized.value.name,
      birthDate: normalized.value.birthDate,
      petTypeId: normalized.value.petTypeId,
      ownerId: owner.id,
    });
    this.store.atomic(() => this.store.insertPet(pet));
    return ServiceResult.success(pet);
  }

  updatePet(ownerId, petId, input) {
    const owner = this.store.findOwner(ownerId);
    if (!owner || !(owner instanceof Owner)) return ServiceResult.notFound();
    const pet = this.store.findPetForOwner(owner.id, petId);
    if (!pet || !(pet instanceof Pet)) return ServiceResult.notFound();
    const normalized = normalizePetInput(input, this.clock);
    if (normalized.field) return ServiceResult.validation(normalized.field);
    const petType = this.store.findPetType(normalized.value.petTypeId);
    if (!petType || !(petType instanceof PetType)) return ServiceResult.validation("petTypeId");
    const duplicate = this.store
      .listPetsForOwner(owner.id)
      .some(
        (candidate) =>
          candidate.id !== pet.id && asciiFold(candidate.name) === asciiFold(normalized.value.name)
      );
    if (duplicate) return ServiceResult.conflict("name");
    pet.name = normalized.value.name;
    pet.birthDate = normalized.value.birthDate;
    pet.typeId = normalized.value.petTypeId;
    this.store.atomic(() => this.store.updatePet(pet));
    return ServiceResult.success(pet);
  }
}

module.exports = PetService;
