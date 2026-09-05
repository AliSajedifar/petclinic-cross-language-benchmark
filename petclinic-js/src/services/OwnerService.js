const Owner = require("../models/Owner");
const { asciiFold, isPositiveInteger, normalizeOwnerInput } = require("../validators");
const { ServiceResult } = require("./ServiceResult");

const PAGE_SIZE = 5;

function compareText(left, right) {
  if (left < right) return -1;
  if (left > right) return 1;
  return 0;
}

function compareOwners(left, right) {
  return (
    compareText(left.lastName, right.lastName) ||
    compareText(left.firstName, right.firstName) ||
    left.id - right.id
  );
}

class OwnerService {
  constructor(store, clock) {
    this.store = store;
    this.clock = clock;
  }

  searchOwners(prefix, page) {
    if (typeof prefix !== "string" || !isPositiveInteger(page)) {
      return ServiceResult.validation(!isPositiveInteger(page) ? "page" : "prefix");
    }
    const foldedPrefix = asciiFold(prefix);
    const owners = this.store
      .listOwners()
      .filter((owner) => asciiFold(owner.lastName).startsWith(foldedPrefix))
      .sort(compareOwners);
    const start = (page - 1) * PAGE_SIZE;
    return ServiceResult.success({
      items: owners.slice(start, start + PAGE_SIZE),
      totalItems: owners.length,
      page,
      pageSize: PAGE_SIZE,
      totalPages: Math.ceil(owners.length / PAGE_SIZE),
    });
  }

  getOwner(ownerId) {
    const owner = this.store.findOwner(ownerId);
    if (!owner) return ServiceResult.notFound();
    return ServiceResult.success(owner);
  }

  createOwner(input) {
    const normalized = normalizeOwnerInput(input);
    if (normalized.field) return ServiceResult.validation(normalized.field);
    const owner = new Owner(normalized.value);
    this.store.atomic(() => this.store.insertOwner(owner));
    return ServiceResult.success(owner);
  }

  updateOwner(ownerId, input) {
    const owner = this.store.findOwner(ownerId);
    if (!owner) return ServiceResult.notFound();
    const normalized = normalizeOwnerInput(input);
    if (normalized.field) return ServiceResult.validation(normalized.field);
    owner.firstName = normalized.value.firstName;
    owner.lastName = normalized.value.lastName;
    owner.address = normalized.value.address;
    owner.city = normalized.value.city;
    owner.telephone = normalized.value.telephone;
    this.store.atomic(() => this.store.updateOwner(owner));
    return ServiceResult.success(owner);
  }
}

module.exports = OwnerService;
