const { NOT_FOUND, SUCCESS } = require("../services/ServiceResult");

function loadOwnerPet(ownerService, store, ownerId, petId) {
  const ownerResult = ownerService.getOwner(ownerId);
  if (ownerResult.category !== SUCCESS) return { category: NOT_FOUND, data: null };
  const pet = store.findPetForOwner(ownerId, petId);
  if (!pet) return { category: NOT_FOUND, data: null };
  return { category: SUCCESS, data: { owner: ownerResult.data, pet } };
}

module.exports = { loadOwnerPet };
