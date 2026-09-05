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
package org.springframework.samples.petclinic.owner;

import java.time.Clock;
import java.time.LocalDate;
import java.util.Map;

import org.springframework.http.HttpStatus;
import org.springframework.samples.petclinic.application.OwnerService;
import org.springframework.samples.petclinic.application.ResultCategory;
import org.springframework.samples.petclinic.application.ServiceResult;
import org.springframework.samples.petclinic.application.VisitInput;
import org.springframework.samples.petclinic.application.VisitService;
import org.springframework.stereotype.Controller;
import org.springframework.validation.BindingResult;
import org.springframework.web.bind.WebDataBinder;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.InitBinder;
import org.springframework.web.bind.annotation.ModelAttribute;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.server.ResponseStatusException;
import org.springframework.web.servlet.mvc.support.RedirectAttributes;

import jakarta.validation.Valid;

@Controller
class VisitController {

	private static final String VISIT_FORM = "pets/createOrUpdateVisitForm";

	private final OwnerService ownerService;

	private final VisitService visitService;

	private final Clock clock;

	VisitController(OwnerService ownerService, VisitService visitService, Clock clock) {
		this.ownerService = ownerService;
		this.visitService = visitService;
		this.clock = clock;
	}

	@InitBinder
	void setAllowedFields(WebDataBinder dataBinder) {
		dataBinder.setDisallowedFields("id", "*.id");
	}

	@ModelAttribute("visit")
	Visit loadPetWithVisit(@PathVariable("ownerId") int ownerId, @PathVariable("petId") int petId,
			Map<String, Object> model) {
		ServiceResult<Owner> ownerResult = this.ownerService.getOwner(ownerId);
		if (ownerResult.category() == ResultCategory.NOT_FOUND) {
			throw notFound();
		}
		Owner owner = ownerResult.data();
		Pet pet = owner.getPet(petId);
		if (pet == null) {
			throw notFound();
		}
		model.put("pet", pet);
		model.put("owner", owner);
		Visit visit = new Visit();
		visit.setDate(LocalDate.now(this.clock).plusDays(1));
		return visit;
	}

	@ModelAttribute("minVisitDate")
	LocalDate minVisitDate() {
		return LocalDate.now(this.clock).plusDays(1);
	}

	@GetMapping("/owners/{ownerId}/pets/{petId}/visits/new")
	String initNewVisitForm() {
		return VISIT_FORM;
	}

	@PostMapping("/owners/{ownerId}/pets/{petId}/visits/new")
	String processNewVisitForm(@PathVariable("ownerId") int ownerId, @PathVariable("petId") int petId,
			@Valid Visit visit, BindingResult binding, RedirectAttributes redirectAttributes) {
		if (binding.hasErrors()) {
			return VISIT_FORM;
		}
		ServiceResult<Visit> result = this.visitService.createVisit(ownerId, petId,
				new VisitInput(visit.getDate(), visit.getDescription()));
		if (result.category() == ResultCategory.NOT_FOUND) {
			throw notFound();
		}
		if (result.category() != ResultCategory.SUCCESS) {
			binding.rejectValue(result.field(), result.category().name().toLowerCase(), result.category().name());
			return VISIT_FORM;
		}
		redirectAttributes.addFlashAttribute("message", "Your visit has been booked");
		return "redirect:/owners/{ownerId}";
	}

	private ResponseStatusException notFound() {
		return new ResponseStatusException(HttpStatus.NOT_FOUND);
	}

}
