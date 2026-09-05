package org.springframework.samples.petclinic.application;

import java.time.Clock;
import java.time.LocalDate;
import java.util.Objects;

import org.springframework.samples.petclinic.owner.Owner;
import org.springframework.samples.petclinic.owner.OwnerRepository;
import org.springframework.samples.petclinic.owner.Pet;
import org.springframework.samples.petclinic.owner.PetType;
import org.springframework.samples.petclinic.owner.PetTypeRepository;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
public class PetService {

	private final OwnerRepository owners;

	private final PetTypeRepository petTypes;

	private final Clock clock;

	public PetService(OwnerRepository owners, PetTypeRepository petTypes, Clock clock) {
		this.owners = owners;
		this.petTypes = petTypes;
		this.clock = clock;
	}

	@Transactional
	public ServiceResult<Pet> createPet(int ownerId, PetInput input) {
		Owner owner = this.owners.findById(ownerId).orElse(null);
		if (owner == null) {
			return ServiceResult.notFound();
		}
		String invalidField = validate(input);
		if (invalidField != null) {
			return ServiceResult.validationError(invalidField);
		}
		PetType petType = this.petTypes.findById(input.petTypeId()).orElse(null);
		if (petType == null) {
			return ServiceResult.validationError("petTypeId");
		}
		String name = CanonicalText.trimAscii(input.name());
		if (hasDuplicate(owner, name, null)) {
			return ServiceResult.conflict("name");
		}
		Pet pet = new Pet();
		apply(pet, name, input.birthDate(), petType);
		owner.addPet(pet);
		// The owner is managed in this transaction; flushing cascades persistence to this
		// Pet.
		this.owners.flush();
		return ServiceResult.success(pet);
	}

	@Transactional
	public ServiceResult<Pet> updatePet(int ownerId, int petId, PetInput input) {
		Owner owner = this.owners.findById(ownerId).orElse(null);
		if (owner == null) {
			return ServiceResult.notFound();
		}
		Pet pet = owner.getPet(petId);
		if (pet == null) {
			return ServiceResult.notFound();
		}
		String invalidField = validate(input);
		if (invalidField != null) {
			return ServiceResult.validationError(invalidField);
		}
		PetType petType = this.petTypes.findById(input.petTypeId()).orElse(null);
		if (petType == null) {
			return ServiceResult.validationError("petTypeId");
		}
		String name = CanonicalText.trimAscii(input.name());
		if (hasDuplicate(owner, name, petId)) {
			return ServiceResult.conflict("name");
		}
		apply(pet, name, input.birthDate(), petType);
		Owner savedOwner = this.owners.saveAndFlush(owner);
		return ServiceResult.success(savedOwner.getPet(petId));
	}

	private String validate(PetInput input) {
		if (input == null || !CanonicalText.hasStoredText(input.name())) {
			return "name";
		}
		LocalDate currentDate = LocalDate.now(this.clock);
		if (input.birthDate() == null || input.birthDate().isAfter(currentDate)) {
			return "birthDate";
		}
		if (input.petTypeId() == null || input.petTypeId() < 1) {
			return "petTypeId";
		}
		return null;
	}

	private boolean hasDuplicate(Owner owner, String name, Integer selfId) {
		String foldedName = CanonicalText.foldAscii(name);
		return owner.getPets()
			.stream()
			.anyMatch(existing -> !Objects.equals(existing.getId(), selfId)
					&& CanonicalText.foldAscii(existing.getName()).equals(foldedName));
	}

	private void apply(Pet pet, String name, LocalDate birthDate, PetType petType) {
		pet.setName(name);
		pet.setBirthDate(birthDate);
		pet.setType(petType);
	}

}
