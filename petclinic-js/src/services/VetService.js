const Vet = require("../models/Vet");
const Specialty = require("../models/Specialty");
const { isPositiveInteger } = require("../validators");
const { ServiceResult } = require("./ServiceResult");

const PAGE_SIZE = 5;

function compareText(left, right) {
  if (left < right) return -1;
  if (left > right) return 1;
  return 0;
}

function compareVets(left, right) {
  return (
    compareText(left.lastName, right.lastName) ||
    compareText(left.firstName, right.firstName) ||
    left.id - right.id
  );
}

function compareSpecialties(left, right) {
  return compareText(left.name, right.name) || left.id - right.id;
}

class VetService {
  constructor(store, clock) {
    this.store = store;
    this.clock = clock;
  }

  listVets(page) {
    if (!isPositiveInteger(page)) return ServiceResult.validation("page");
    const vets = this.store.listVets().filter((vet) => vet instanceof Vet).sort(compareVets);
    for (const vet of vets) {
      vet._specialties = vet.specialties
        .filter((specialty) => specialty instanceof Specialty)
        .sort(compareSpecialties);
    }
    const start = (page - 1) * PAGE_SIZE;
    return ServiceResult.success({
      items: vets.slice(start, start + PAGE_SIZE),
      totalItems: vets.length,
      page,
      pageSize: PAGE_SIZE,
      totalPages: Math.ceil(vets.length / PAGE_SIZE),
    });
  }
}

module.exports = VetService;
