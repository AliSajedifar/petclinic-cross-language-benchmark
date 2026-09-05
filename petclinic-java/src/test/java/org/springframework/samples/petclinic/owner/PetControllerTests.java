package org.springframework.samples.petclinic.owner;

// Modified for the controlled PetClinic cross-language subject.
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.BDDMockito.given;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.model;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.view;

import java.time.LocalDate;
import java.util.List;

import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.condition.DisabledInNativeImage;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.context.annotation.ComponentScan;
import org.springframework.context.annotation.FilterType;
import org.springframework.samples.petclinic.application.OwnerService;
import org.springframework.samples.petclinic.application.PetInput;
import org.springframework.samples.petclinic.application.PetService;
import org.springframework.samples.petclinic.application.ServiceResult;
import org.springframework.test.context.aot.DisabledInAotMode;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;

@WebMvcTest(value = PetController.class,
		includeFilters = @ComponentScan.Filter(value = PetTypeFormatter.class, type = FilterType.ASSIGNABLE_TYPE))
@DisabledInNativeImage
@DisabledInAotMode
class PetControllerTests {

	@Autowired
	private MockMvc mockMvc;

	@MockitoBean
	private OwnerService ownerService;

	@MockitoBean
	private PetService petService;

	@MockitoBean
	private PetTypeRepository petTypes;

	@BeforeEach
	void setUp() {
		PetType dog = new PetType();
		dog.setId(2);
		dog.setName("dog");
		given(this.petTypes.findPetTypes()).willReturn(List.of(dog));
		Owner owner = new Owner();
		owner.setId(1);
		Pet pet = new Pet();
		pet.setId(1);
		pet.setName("Leo");
		pet.setBirthDate(LocalDate.parse("2010-09-07"));
		pet.setType(dog);
		owner.addPet(pet);
		given(this.ownerService.getOwner(1)).willReturn(ServiceResult.success(owner));
	}

	@Test
	void initCreationForm() throws Exception {
		this.mockMvc.perform(get("/owners/1/pets/new"))
			.andExpect(status().isOk())
			.andExpect(model().attributeExists("owner", "pet"))
			.andExpect(view().name("pets/createOrUpdatePetForm"));
	}

	@Test
	void creationDelegatesToService() throws Exception {
		Pet created = new Pet();
		created.setId(14);
		given(this.petService.createPet(eq(1), any(PetInput.class))).willReturn(ServiceResult.success(created));
		this.mockMvc.perform(
				post("/owners/1/pets/new").param("name", "Nova").param("type", "dog").param("birthDate", "2026-09-04"))
			.andExpect(status().isFound())
			.andExpect(view().name("redirect:/owners/{ownerId}"));
	}

	@Test
	void ownerPetMismatchMapsTo404() throws Exception {
		this.mockMvc.perform(get("/owners/1/pets/2/edit")).andExpect(status().isNotFound());
		this.mockMvc.perform(post("/owners/1/pets/2/edit")).andExpect(status().isNotFound());
	}

}
