package org.springframework.samples.petclinic.application;

import java.util.List;

public record PageResult<T>(List<T> items, long totalItems, int page, int pageSize, int totalPages) {

	public PageResult {
		items = List.copyOf(items);
	}

}
