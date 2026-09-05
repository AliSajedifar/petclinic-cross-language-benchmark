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

import java.util.List;

import org.springframework.http.HttpStatus;
import org.springframework.samples.petclinic.application.OwnerInput;
import org.springframework.samples.petclinic.application.OwnerService;
import org.springframework.samples.petclinic.application.PageResult;
import org.springframework.samples.petclinic.application.ResultCategory;
import org.springframework.samples.petclinic.application.ServiceResult;
import org.springframework.stereotype.Controller;
import org.springframework.ui.Model;
import org.springframework.validation.BindingResult;
import org.springframework.web.bind.WebDataBinder;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.InitBinder;
import org.springframework.web.bind.annotation.ModelAttribute;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.server.ResponseStatusException;
import org.springframework.web.servlet.ModelAndView;
import org.springframework.web.servlet.mvc.support.RedirectAttributes;

import jakarta.validation.Valid;

@Controller
class OwnerController {

	private static final String VIEWS_OWNER_CREATE_OR_UPDATE_FORM = "owners/createOrUpdateOwnerForm";

	private final OwnerService ownerService;

	OwnerController(OwnerService ownerService) {
		this.ownerService = ownerService;
	}

	@InitBinder
	void setAllowedFields(WebDataBinder dataBinder) {
		dataBinder.setDisallowedFields("id", "*.id");
	}

	@ModelAttribute("owner")
	Owner findOwner(@PathVariable(name = "ownerId", required = false) Integer ownerId) {
		if (ownerId == null) {
			return new Owner();
		}
		ServiceResult<Owner> result = this.ownerService.getOwner(ownerId);
		if (result.category() == ResultCategory.NOT_FOUND) {
			throw notFound();
		}
		return result.data();
	}

	@GetMapping("/owners/new")
	String initCreationForm() {
		return VIEWS_OWNER_CREATE_OR_UPDATE_FORM;
	}

	@PostMapping("/owners/new")
	String processCreationForm(@Valid Owner owner, BindingResult binding, RedirectAttributes redirectAttributes) {
		if (binding.hasErrors()) {
			return VIEWS_OWNER_CREATE_OR_UPDATE_FORM;
		}
		ServiceResult<Owner> result = this.ownerService.createOwner(toInput(owner));
		if (result.category() != ResultCategory.SUCCESS) {
			reject(binding, result);
			return VIEWS_OWNER_CREATE_OR_UPDATE_FORM;
		}
		redirectAttributes.addFlashAttribute("message", "New Owner Created");
		return "redirect:/owners/" + result.data().getId();
	}

	@GetMapping("/owners/find")
	String initFindForm() {
		return "owners/findOwners";
	}

	@GetMapping("/owners")
	String processFindForm(@RequestParam(defaultValue = "1") int page, Owner owner, BindingResult binding,
			Model model) {
		String lastName = owner.getLastName() == null ? "" : owner.getLastName().strip();
		ServiceResult<PageResult<Owner>> result = this.ownerService.searchOwners(lastName, page);
		if (result.category() == ResultCategory.VALIDATION_ERROR) {
			throw new ResponseStatusException(HttpStatus.BAD_REQUEST);
		}
		PageResult<Owner> owners = result.data();
		if (owners.items().isEmpty()) {
			binding.rejectValue("lastName", "notFound", "not found");
			return "owners/findOwners";
		}
		if (owners.totalItems() == 1) {
			return "redirect:/owners/" + owners.items().get(0).getId();
		}
		return addPaginationModel(model, owners);
	}

	private String addPaginationModel(Model model, PageResult<Owner> page) {
		List<Owner> listOwners = page.items();
		model.addAttribute("currentPage", page.page());
		model.addAttribute("totalPages", page.totalPages());
		model.addAttribute("totalItems", page.totalItems());
		model.addAttribute("listOwners", listOwners);
		return "owners/ownersList";
	}

	@GetMapping("/owners/{ownerId}/edit")
	String initUpdateOwnerForm() {
		return VIEWS_OWNER_CREATE_OR_UPDATE_FORM;
	}

	@PostMapping("/owners/{ownerId}/edit")
	String processUpdateOwnerForm(@Valid Owner owner, BindingResult binding, @PathVariable("ownerId") int ownerId,
			RedirectAttributes redirectAttributes) {
		if (binding.hasErrors()) {
			return VIEWS_OWNER_CREATE_OR_UPDATE_FORM;
		}
		ServiceResult<Owner> result = this.ownerService.updateOwner(ownerId, toInput(owner));
		if (result.category() == ResultCategory.NOT_FOUND) {
			throw notFound();
		}
		if (result.category() != ResultCategory.SUCCESS) {
			reject(binding, result);
			return VIEWS_OWNER_CREATE_OR_UPDATE_FORM;
		}
		redirectAttributes.addFlashAttribute("message", "Owner Values Updated");
		return "redirect:/owners/{ownerId}";
	}

	@GetMapping("/owners/{ownerId}")
	ModelAndView showOwner(@ModelAttribute("owner") Owner owner) {
		ModelAndView modelAndView = new ModelAndView("owners/ownerDetails");
		modelAndView.addObject(owner);
		return modelAndView;
	}

	private OwnerInput toInput(Owner owner) {
		return new OwnerInput(owner.getFirstName(), owner.getLastName(), owner.getAddress(), owner.getCity(),
				owner.getTelephone());
	}

	private void reject(BindingResult binding, ServiceResult<?> result) {
		if (result.field() == null) {
			binding.reject("controlledCore", result.category().name());
		}
		else {
			binding.rejectValue(result.field(), result.category().name().toLowerCase(), result.category().name());
		}
	}

	private ResponseStatusException notFound() {
		return new ResponseStatusException(HttpStatus.NOT_FOUND);
	}

}
