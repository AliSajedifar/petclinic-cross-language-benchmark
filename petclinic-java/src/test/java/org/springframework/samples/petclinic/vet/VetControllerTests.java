package org.springframework.samples.petclinic.vet;

// Modified for the controlled PetClinic cross-language subject.
import static org.hamcrest.Matchers.aMapWithSize;
import static org.hamcrest.Matchers.hasSize;
import static org.mockito.BDDMockito.given;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.content;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import java.util.List;

import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.condition.DisabledInNativeImage;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.http.MediaType;
import org.springframework.samples.petclinic.application.PageResult;
import org.springframework.samples.petclinic.application.ServiceResult;
import org.springframework.samples.petclinic.application.VetService;
import org.springframework.test.context.aot.DisabledInAotMode;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;

@WebMvcTest(VetController.class)
@DisabledInNativeImage
@DisabledInAotMode
class VetControllerTests {

	@Autowired
	private MockMvc mockMvc;

	@MockitoBean
	private VetService vetService;

	@BeforeEach
	void setUp() {
		Vet james = new Vet();
		james.setId(1);
		james.setFirstName("James");
		james.setLastName("Carter");
		PageResult<Vet> page = new PageResult<>(List.of(james), 1, 1, 5, 1);
		given(this.vetService.listVets(1)).willReturn(ServiceResult.success(page));
	}

	@Test
	void resourceUsesExactProjection() throws Exception {
		this.mockMvc.perform(get("/vets").accept(MediaType.APPLICATION_JSON))
			.andExpect(status().isOk())
			.andExpect(content().contentTypeCompatibleWith(MediaType.APPLICATION_JSON))
			.andExpect(jsonPath("$", aMapWithSize(1)))
			.andExpect(jsonPath("$.vetList", hasSize(1)))
			.andExpect(jsonPath("$.vetList[0]", aMapWithSize(4)))
			.andExpect(jsonPath("$.vetList[0].id").value(1))
			.andExpect(jsonPath("$.vetList[0].firstName").value("James"))
			.andExpect(jsonPath("$.vetList[0].lastName").value("Carter"))
			.andExpect(jsonPath("$.vetList[0].specialties", hasSize(0)));
	}

}
