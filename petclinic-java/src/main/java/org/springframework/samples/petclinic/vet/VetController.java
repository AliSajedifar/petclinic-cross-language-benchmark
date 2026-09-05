/*
 * Copyright 2012-2025 the original author or authors.
 * Modified for the controlled PetClinic cross-language subject.
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *      https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package org.springframework.samples.petclinic.vet;

import java.util.List;

import org.springframework.http.HttpStatus;
import org.springframework.samples.petclinic.application.PageResult;
import org.springframework.samples.petclinic.application.ResultCategory;
import org.springframework.samples.petclinic.application.ServiceResult;
import org.springframework.samples.petclinic.application.VetService;
import org.springframework.stereotype.Controller;
import org.springframework.ui.Model;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.ResponseBody;
import org.springframework.web.server.ResponseStatusException;

@Controller
class VetController {

	private final VetService vetService;

	VetController(VetService vetService) {
		this.vetService = vetService;
	}

	@GetMapping("/vets.html")
	String showVetList(@RequestParam(defaultValue = "1") int page, Model model) {
		PageResult<Vet> vets = requirePage(this.vetService.listVets(page));
		model.addAttribute("currentPage", vets.page());
		model.addAttribute("totalPages", vets.totalPages());
		model.addAttribute("totalItems", vets.totalItems());
		model.addAttribute("listVets", vets.items());
		return "vets/vetList";
	}

	@GetMapping("/vets")
	@ResponseBody
	VetListResponse showResourcesVetList(@RequestParam(defaultValue = "1") int page) {
		PageResult<Vet> vets = requirePage(this.vetService.listVets(page));
		List<VetJson> items = vets.items().stream().map(this::toJson).toList();
		return new VetListResponse(items);
	}

	private PageResult<Vet> requirePage(ServiceResult<PageResult<Vet>> result) {
		if (result.category() == ResultCategory.VALIDATION_ERROR) {
			throw new ResponseStatusException(HttpStatus.BAD_REQUEST);
		}
		return result.data();
	}

	private VetJson toJson(Vet vet) {
		List<SpecialtyJson> specialties = vet.getSpecialties()
			.stream()
			.map(specialty -> new SpecialtyJson(specialty.getId(), specialty.getName()))
			.toList();
		return new VetJson(vet.getId(), vet.getFirstName(), vet.getLastName(), specialties);
	}

	record VetListResponse(List<VetJson> vetList) {
	}

	record VetJson(Integer id, String firstName, String lastName, List<SpecialtyJson> specialties) {
	}

	record SpecialtyJson(Integer id, String name) {
	}

}
