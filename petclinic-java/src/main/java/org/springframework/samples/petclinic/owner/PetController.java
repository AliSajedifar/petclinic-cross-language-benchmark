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

import java.util.Collection;

import org.springframework.http.HttpStatus;
import org.springframework.samples.petclinic.application.OwnerService;
import org.springframework.samples.petclinic.application.PetInput;
import org.springframework.samples.petclinic.application.PetService;
import org.springframework.samples.petclinic.application.ResultCategory;
import org.springframework.samples.petclinic.application.ServiceResult;
import org.springframework.stereotype.Controller;
import org.springframework.validation.BindingResult;
import org.springframework.web.bind.WebDataBinder;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.InitBinder;
import org.springframework.web.bind.annotation.ModelAttribute;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.server.ResponseStatusException;
import org.springframework.web.servlet.mvc.support.RedirectAttributes;

import jakarta.validation.Valid;

@Controller
@RequestMapping("/owners/{ownerId}")
class PetController {

	private static final String VIEWS_PETS_CREATE_OR_UPDATE_FORM = "pets/createOrUpdatePetForm";

	private final OwnerService ownerService;

	private final PetService petService;

	private final PetTypeRepository petTypes;

	PetController(OwnerService ownerService, PetService petService, PetTypeRepository petTypes) {
		this.ownerService = ownerService;
		this.petService = petService;
		this.petTypes = petTypes;
	}

	@ModelAttribute("types")
	Collection<PetType> populatePetTypes() {
		return this.petTypes.findPetTypes();
	}

	@ModelAttribute("owner")
	Owner findOwner(@PathVariable("ownerId") int ownerId) {
		ServiceResult<Owner> result = this.ownerService.getOwner(ownerId);
		if (result.category() == ResultCategory.NOT_FOUND) {
			throw notFound();
		}
		return result.data();
	}

	@ModelAttribute("pet")
	Pet findPet(@PathVariable("ownerId") int ownerId, @PathVariable(name = "petId", required = false) Integer petId) {
		if (petId == null) {
			return new Pet();
		}
		ServiceResult<Owner> result = this.ownerService.getOwner(ownerId);
		if (result.category() == ResultCategory.NOT_FOUND) {
			throw notFound();
		}
		Pet pet = result.data().getPet(petId);
		if (pet == null) {
			throw notFound();
		}
		return pet;
	}

	@InitBinder("owner")
	void initOwnerBinder(WebDataBinder dataBinder) {
		dataBinder.setDisallowedFields("id", "*.id");
	}

	@InitBinder("pet")
	void initPetBinder(WebDataBinder dataBinder) {
		dataBinder.setValidator(new PetValidator());
		dataBinder.setDisallowedFields("id", "*.id");
	}

	@GetMapping("/pets/new")
	String initCreationForm() {
		return VIEWS_PETS_CREATE_OR_UPDATE_FORM;
	}

	@PostMapping("/pets/new")
	String processCreationForm(@PathVariable("ownerId") int ownerId, @Valid Pet pet, BindingResult binding,
			RedirectAttributes redirectAttributes) {
		if (binding.hasErrors()) {
			return VIEWS_PETS_CREATE_OR_UPDATE_FORM;
		}
		ServiceResult<Pet> result = this.petService.createPet(ownerId, toInput(pet));
		if (result.category() != ResultCategory.SUCCESS) {
			reject(binding, result);
			return VIEWS_PETS_CREATE_OR_UPDATE_FORM;
		}
		redirectAttributes.addFlashAttribute("message", "New Pet has been Added");
		return "redirect:/owners/{ownerId}";
	}

	@GetMapping("/pets/{petId}/edit")
	String initUpdateForm() {
		return VIEWS_PETS_CREATE_OR_UPDATE_FORM;
	}

	@PostMapping("/pets/{petId}/edit")
	String processUpdateForm(@PathVariable("ownerId") int ownerId, @PathVariable("petId") int petId, @Valid Pet pet,
			BindingResult binding, RedirectAttributes redirectAttributes) {
		if (binding.hasErrors()) {
			return VIEWS_PETS_CREATE_OR_UPDATE_FORM;
		}
		ServiceResult<Pet> result = this.petService.updatePet(ownerId, petId, toInput(pet));
		if (result.category() == ResultCategory.NOT_FOUND) {
			throw notFound();
		}
		if (result.category() != ResultCategory.SUCCESS) {
			reject(binding, result);
			return VIEWS_PETS_CREATE_OR_UPDATE_FORM;
		}
		redirectAttributes.addFlashAttribute("message", "Pet details has been edited");
		return "redirect:/owners/{ownerId}";
	}

	private PetInput toInput(Pet pet) {
		Integer petTypeId = pet.getType() == null ? null : pet.getType().getId();
		return new PetInput(pet.getName(), pet.getBirthDate(), petTypeId);
	}

	private void reject(BindingResult binding, ServiceResult<?> result) {
		String field = "petTypeId".equals(result.field()) ? "type" : result.field();
		if (field == null) {
			binding.reject("controlledCore", result.category().name());
		}
		else {
			binding.rejectValue(field, result.category().name().toLowerCase(), result.category().name());
		}
	}

	private ResponseStatusException notFound() {
		return new ResponseStatusException(HttpStatus.NOT_FOUND);
	}

}
