const Owner = require("../models/Owner");
const Pet = require("../models/Pet");
const Visit = require("../models/Visit");
const { normalizeVisitInput } = require("../validators");
const { ServiceResult } = require("./ServiceResult");

class VisitService {
  constructor(store, clock) {
    this.store = store;
    this.clock = clock;
  }

  createVisit(ownerId, petId, input) {
    const owner = this.store.findOwner(ownerId);
    if (!owner || !(owner instanceof Owner)) return ServiceResult.notFound();
    const pet = this.store.findPetForOwner(owner.id, petId);
    if (!pet || !(pet instanceof Pet)) return ServiceResult.notFound();
    const normalized = normalizeVisitInput(input, this.clock);
    if (normalized.field) return ServiceResult.validation(normalized.field);
    const visit = new Visit({
      petId: pet.id,
      date: normalized.value.date,
      description: normalized.value.description,
    });
    this.store.atomic(() => this.store.insertVisit(visit));
    return ServiceResult.success(visit);
  }
}

module.exports = VisitService;
