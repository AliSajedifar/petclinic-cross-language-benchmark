package org.springframework.samples.petclinic.application;

import java.time.Clock;
import java.time.LocalDate;
import java.util.Comparator;

import org.springframework.samples.petclinic.owner.Owner;
import org.springframework.samples.petclinic.owner.OwnerRepository;
import org.springframework.samples.petclinic.owner.Pet;
import org.springframework.samples.petclinic.owner.Visit;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
public class VisitService {

	private final OwnerRepository owners;

	private final Clock clock;

	public VisitService(OwnerRepository owners, Clock clock) {
		this.owners = owners;
		this.clock = clock;
	}

	@Transactional
	public ServiceResult<Visit> createVisit(int ownerId, int petId, VisitInput input) {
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
		Visit visit = new Visit();
		visit.setDate(input.date());
		visit.setDescription(CanonicalText.trimAscii(input.description()));
		pet.addVisit(visit);
		Owner savedOwner = this.owners.saveAndFlush(owner);
		Visit savedVisit = savedOwner.getPet(petId)
			.getVisits()
			.stream()
			.max(Comparator.comparing(Visit::getId))
			.orElseThrow();
		return ServiceResult.success(savedVisit);
	}

	private String validate(VisitInput input) {
		if (input == null || input.date() == null || !input.date().isAfter(LocalDate.now(this.clock))) {
			return "date";
		}
		if (!CanonicalText.hasStoredText(input.description())) {
			return "description";
		}
		return null;
	}

}
