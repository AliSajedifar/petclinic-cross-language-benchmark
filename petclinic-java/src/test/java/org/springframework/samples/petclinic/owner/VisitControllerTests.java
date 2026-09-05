package org.springframework.samples.petclinic.owner;

// Modified for the controlled PetClinic cross-language subject.
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.BDDMockito.given;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.view;

import java.time.Clock;
import java.time.Instant;
import java.time.LocalDate;
import java.time.ZoneOffset;

import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.condition.DisabledInNativeImage;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.samples.petclinic.application.OwnerService;
import org.springframework.samples.petclinic.application.ServiceResult;
import org.springframework.samples.petclinic.application.VisitInput;
import org.springframework.samples.petclinic.application.VisitService;
import org.springframework.test.context.aot.DisabledInAotMode;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;

@WebMvcTest(VisitController.class)
@DisabledInNativeImage
@DisabledInAotMode
class VisitControllerTests {

	@Autowired
	private MockMvc mockMvc;

	@MockitoBean
	private OwnerService ownerService;

	@MockitoBean
	private VisitService visitService;

	@MockitoBean
	private Clock clock;

	@BeforeEach
	void setUp() {
		given(this.clock.instant()).willReturn(Instant.parse("2026-09-04T12:00:00Z"));
		given(this.clock.getZone()).willReturn(ZoneOffset.UTC);
		Owner owner = new Owner();
		owner.setId(1);
		Pet pet = new Pet();
		pet.setId(1);
		pet.setName("Leo");
		pet.setBirthDate(LocalDate.parse("2010-09-07"));
		owner.addPet(pet);
		given(this.ownerService.getOwner(1)).willReturn(ServiceResult.success(owner));
	}

	@Test
	void initNewVisitFormUsesFixedClock() throws Exception {
		this.mockMvc.perform(get("/owners/1/pets/1/visits/new"))
			.andExpect(status().isOk())
			.andExpect(view().name("pets/createOrUpdateVisitForm"));
	}

	@Test
	void creationDelegatesToService() throws Exception {
		Visit visit = new Visit();
		visit.setId(5);
		given(this.visitService.createVisit(eq(1), eq(1), any(VisitInput.class)))
			.willReturn(ServiceResult.success(visit));
		this.mockMvc
			.perform(post("/owners/1/pets/1/visits/new").param("date", "2026-09-05").param("description", "checkup"))
			.andExpect(status().isFound())
			.andExpect(view().name("redirect:/owners/{ownerId}"));
	}

	@Test
	void ownerPetMismatchMapsTo404() throws Exception {
		this.mockMvc.perform(get("/owners/1/pets/2/visits/new")).andExpect(status().isNotFound());
		this.mockMvc.perform(post("/owners/1/pets/2/visits/new")).andExpect(status().isNotFound());
	}

}
