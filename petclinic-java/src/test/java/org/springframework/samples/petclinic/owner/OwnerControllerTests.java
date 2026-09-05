package org.springframework.samples.petclinic.owner;

// Modified for the controlled PetClinic cross-language subject.
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.BDDMockito.given;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.model;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.redirectedUrl;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.view;

import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.condition.DisabledInNativeImage;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.samples.petclinic.application.OwnerInput;
import org.springframework.samples.petclinic.application.OwnerService;
import org.springframework.samples.petclinic.application.ServiceResult;
import org.springframework.test.context.aot.DisabledInAotMode;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;

@WebMvcTest(OwnerController.class)
@DisabledInNativeImage
@DisabledInAotMode
class OwnerControllerTests {

	@Autowired
	private MockMvc mockMvc;

	@MockitoBean
	private OwnerService ownerService;

	@Test
	void initCreationForm() throws Exception {
		this.mockMvc.perform(get("/owners/new"))
			.andExpect(status().isOk())
			.andExpect(model().attributeExists("owner"))
			.andExpect(view().name("owners/createOrUpdateOwnerForm"));
	}

	@Test
	void tokenlessCreationDelegatesAndRedirects() throws Exception {
		Owner created = owner(11);
		given(this.ownerService.createOwner(any(OwnerInput.class))).willReturn(ServiceResult.success(created));
		this.mockMvc
			.perform(post("/owners/new").param("firstName", "Alice")
				.param("lastName", "Zephyr")
				.param("address", "1 Main St.")
				.param("city", "Madison")
				.param("telephone", "6085550000"))
			.andExpect(status().isFound())
			.andExpect(redirectedUrl("/owners/11"));
	}

	@Test
	void missingOwnerMapsTo404() throws Exception {
		given(this.ownerService.getOwner(999)).willReturn(ServiceResult.notFound());
		this.mockMvc.perform(get("/owners/999")).andExpect(status().isNotFound());
	}

	@Test
	void trailingSlashIsUnmapped() throws Exception {
		this.mockMvc.perform(get("/owners/")).andExpect(status().isNotFound());
	}

	private Owner owner(int id) {
		Owner owner = new Owner();
		owner.setId(id);
		owner.setFirstName("Alice");
		owner.setLastName("Zephyr");
		owner.setAddress("1 Main St.");
		owner.setCity("Madison");
		owner.setTelephone("6085550000");
		return owner;
	}

}
