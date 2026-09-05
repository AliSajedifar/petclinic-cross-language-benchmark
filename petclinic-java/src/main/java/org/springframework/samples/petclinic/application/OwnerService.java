package org.springframework.samples.petclinic.application;

import java.util.Comparator;
import java.util.List;

import org.springframework.samples.petclinic.owner.Owner;
import org.springframework.samples.petclinic.owner.OwnerRepository;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
public class OwnerService {

	private static final int PAGE_SIZE = 5;

	private final OwnerRepository owners;

	public OwnerService(OwnerRepository owners) {
		this.owners = owners;
	}

	@Transactional(readOnly = true)
	public ServiceResult<PageResult<Owner>> searchOwners(String prefix, int page) {
		if (page < 1) {
			return ServiceResult.validationError("page");
		}
		String foldedPrefix = CanonicalText.foldAscii(prefix == null ? "" : prefix);
		List<Owner> matches = this.owners.findAll()
			.stream()
			.filter(owner -> CanonicalText.foldAscii(owner.getLastName()).startsWith(foldedPrefix))
			.sorted(Comparator.comparing(Owner::getLastName)
				.thenComparing(Owner::getFirstName)
				.thenComparing(Owner::getId))
			.toList();
		long offset = ((long) page - 1) * PAGE_SIZE;
		List<Owner> items = offset >= matches.size() ? List.of()
				: matches.subList((int) offset, Math.min((int) offset + PAGE_SIZE, matches.size()));
		int totalPages = (matches.size() + PAGE_SIZE - 1) / PAGE_SIZE;
		return ServiceResult.success(new PageResult<>(items, matches.size(), page, PAGE_SIZE, totalPages));
	}

	@Transactional(readOnly = true)
	public ServiceResult<Owner> getOwner(int ownerId) {
		if (ownerId < 1) {
			return ServiceResult.notFound();
		}
		return this.owners.findById(ownerId).map(ServiceResult::success).orElseGet(ServiceResult::notFound);
	}

	@Transactional
	public ServiceResult<Owner> createOwner(OwnerInput input) {
		String invalidField = validate(input);
		if (invalidField != null) {
			return ServiceResult.validationError(invalidField);
		}
		Owner owner = new Owner();
		apply(owner, input);
		return ServiceResult.success(this.owners.saveAndFlush(owner));
	}

	@Transactional
	public ServiceResult<Owner> updateOwner(int ownerId, OwnerInput input) {
		Owner owner = this.owners.findById(ownerId).orElse(null);
		if (owner == null) {
			return ServiceResult.notFound();
		}
		String invalidField = validate(input);
		if (invalidField != null) {
			return ServiceResult.validationError(invalidField);
		}
		apply(owner, input);
		return ServiceResult.success(this.owners.saveAndFlush(owner));
	}

	private String validate(OwnerInput input) {
		if (input == null || !CanonicalText.hasStoredText(input.firstName())) {
			return "firstName";
		}
		if (!CanonicalText.hasStoredText(input.lastName())) {
			return "lastName";
		}
		if (!CanonicalText.hasStoredText(input.address())) {
			return "address";
		}
		if (!CanonicalText.hasStoredText(input.city())) {
			return "city";
		}
		if (!CanonicalText.isPhone(input.telephone())) {
			return "telephone";
		}
		return null;
	}

	private void apply(Owner owner, OwnerInput input) {
		owner.setFirstName(CanonicalText.trimAscii(input.firstName()));
		owner.setLastName(CanonicalText.trimAscii(input.lastName()));
		owner.setAddress(CanonicalText.trimAscii(input.address()));
		owner.setCity(CanonicalText.trimAscii(input.city()));
		owner.setTelephone(input.telephone());
	}

}
