package org.springframework.samples.petclinic.application;

import java.util.Comparator;
import java.util.List;

import org.springframework.samples.petclinic.vet.Vet;
import org.springframework.samples.petclinic.vet.VetRepository;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

@Service
public class VetService {

	private static final int PAGE_SIZE = 5;

	private final VetRepository vets;

	public VetService(VetRepository vets) {
		this.vets = vets;
	}

	@Transactional(readOnly = true)
	public ServiceResult<PageResult<Vet>> listVets(int page) {
		if (page < 1) {
			return ServiceResult.validationError("page");
		}
		List<Vet> ordered = this.vets.findAll()
			.stream()
			.sorted(Comparator.comparing(Vet::getLastName).thenComparing(Vet::getFirstName).thenComparing(Vet::getId))
			.toList();
		long offset = ((long) page - 1) * PAGE_SIZE;
		List<Vet> items = offset >= ordered.size() ? List.of()
				: ordered.subList((int) offset, Math.min((int) offset + PAGE_SIZE, ordered.size()));
		int totalPages = (ordered.size() + PAGE_SIZE - 1) / PAGE_SIZE;
		return ServiceResult.success(new PageResult<>(items, ordered.size(), page, PAGE_SIZE, totalPages));
	}

}
