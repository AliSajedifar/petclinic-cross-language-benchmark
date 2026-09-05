package org.springframework.samples.petclinic.application;

import static org.assertj.core.api.Assertions.assertThat;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.redirectedUrl;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.model;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.view;

import java.time.LocalDate;
import java.util.List;
import java.util.stream.Stream;

import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.MethodSource;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.samples.petclinic.owner.Owner;
import org.springframework.samples.petclinic.owner.Pet;
import org.springframework.samples.petclinic.owner.Visit;
import org.springframework.test.context.jdbc.Sql;
import org.springframework.test.context.jdbc.SqlConfig;
import org.springframework.test.web.servlet.MockMvc;

/** Supplementary R-01/R-02 comparisons; these are not additional frozen TC cases. */
@SpringBootTest
@AutoConfigureMockMvc
@Sql(scripts = { "classpath:db/h2/schema.sql", "classpath:db/h2/data.sql" },
		config = @SqlConfig(transactionMode = SqlConfig.TransactionMode.ISOLATED))
class ReadinessRegressionTests {

	@Autowired
	private OwnerService owners;

	@Autowired
	private PetService pets;

	@Autowired
	private VisitService visits;

	@Autowired
	private JdbcTemplate jdbc;

	@Autowired
	private MockMvc http;

	static Stream<String> comparisonCases() {
		return Stream.of("R01-create-distinct-dotless-i", "R02-pet-create-service", "R02-pet-create-http",
				"R02-pet-update-service", "R02-pet-update-http", "R02-owner-create-service", "R02-owner-create-http",
				"R02-owner-update-service", "R02-owner-update-http");
	}

	@ParameterizedTest(name = "{0}")
	@MethodSource("comparisonCases")
	void comparisonRegressions(String caseId) throws Exception {
		exerciseTextMutation(caseId);
	}

	static Stream<String> compatibilityCases() {
		return Stream.of("long", "unicode-space")
			.flatMap(text -> Stream.of("pet-create", "pet-update", "owner-create", "owner-update", "visit-create")
				.flatMap(operation -> Stream.of("service", "http")
					.map(transport -> "R02-text-" + text + "-" + operation + "-" + transport)));
	}

	@ParameterizedTest(name = "{0}")
	@MethodSource("compatibilityCases")
	void textCompatibilityRegressions(String caseId) throws Exception {
		exerciseTextMutation(caseId);
	}

	static Stream<String> requiredTextCases() {
		return Stream.of("pet-create", "pet-update", "owner-create", "owner-update", "visit-create")
			.flatMap(operation -> Stream.of("service", "http")
				.map(transport -> "R02-required-" + operation + "-" + transport));
	}

	@ParameterizedTest(name = "{0}")
	@MethodSource("requiredTextCases")
	void asciiBlankTextStillFailsCanonicalValidation(String caseId) throws Exception {
		String before = state();
		assertThat(before).isEqualTo(ControlledCoreContractTests.EXPECTED_SEED);
		boolean update = caseId.contains("update");
		boolean viaHttp = caseId.endsWith("http");
		String blank = " \t\r\n ";
		ServiceResult<?> result = null;
		String field;
		if (caseId.contains("pet")) {
			field = "name";
			PetInput input = new PetInput(blank, LocalDate.parse("2020-01-01"), 1);
			if (viaHttp) {
				this.http
					.perform(post(update ? "/owners/1/pets/1/edit" : "/owners/1/pets/new").param("name", blank)
						.param("birthDate", "2020-01-01")
						.param("type", "cat"))
					.andExpect(status().isOk())
					.andExpect(view().name("pets/createOrUpdatePetForm"))
					.andExpect(model().attributeHasFieldErrorCode("pet", field, "validation_error"));
			}
			else {
				result = update ? this.pets.updatePet(1, 1, input) : this.pets.createPet(1, input);
			}
		}
		else if (caseId.contains("owner")) {
			field = "firstName";
			OwnerInput input = new OwnerInput(blank, "Zephyr", "1 Main St.", "Madison", "6085550000");
			if (viaHttp) {
				this.http
					.perform(post(update ? "/owners/1/edit" : "/owners/new").param("firstName", blank)
						.param("lastName", "Zephyr")
						.param("address", "1 Main St.")
						.param("city", "Madison")
						.param("telephone", "6085550000"))
					.andExpect(status().isOk())
					.andExpect(view().name("owners/createOrUpdateOwnerForm"))
					.andExpect(model().attributeHasFieldErrorCode("owner", field, "validation_error"));
			}
			else {
				result = update ? this.owners.updateOwner(1, input) : this.owners.createOwner(input);
			}
		}
		else {
			field = "description";
			if (viaHttp) {
				this.http
					.perform(
							post("/owners/6/pets/7/visits/new").param("date", "2026-09-05").param("description", blank))
					.andExpect(status().isOk())
					.andExpect(view().name("pets/createOrUpdateVisitForm"))
					.andExpect(model().attributeHasFieldErrorCode("visit", field, "validation_error"));
			}
			else {
				result = this.visits.createVisit(6, 7, new VisitInput(LocalDate.parse("2026-09-05"), blank));
			}
		}
		if (!viaHttp) {
			assertThat(result.category()).isEqualTo(ResultCategory.VALIDATION_ERROR);
			assertThat(result.field()).isEqualTo(field);
			assertThat(result.data()).isNull();
		}
		assertThat(state()).isEqualTo(before);
	}

	private void exerciseTextMutation(String caseId) throws Exception {
		String before = state();
		assertThat(before).isEqualTo(ControlledCoreContractTests.EXPECTED_SEED);
		if (caseId.startsWith("R01")) {
			ServiceResult<Pet> result = this.pets.createPet(4,
					new PetInput("\u0131ggy", LocalDate.parse("2020-01-01"), 1));
			assertThat(result.category()).isEqualTo(ResultCategory.SUCCESS);
			String expected = "pets|14|4|\u0131ggy|2020-01-01|1";
			assertThat(petRow(result.data())).isEqualTo(expected);
			assertChange(before, "pets|14|", expected, true);
			return;
		}
		boolean update = caseId.contains("update");
		boolean viaHttp = caseId.endsWith("http");
		boolean longText = caseId.contains("-long-");
		boolean unicodeSpace = caseId.contains("-unicode-space-");
		if (caseId.contains("pet")) {
			String canonicalName = longText ? "N".repeat(31) : unicodeSpace ? "\u2003" : "Nova";
			String name = " ".repeat(15) + canonicalName + " ".repeat(15);
			int id = update ? 1 : 14;
			String expected = "pets|" + id + "|1|" + canonicalName + "|2020-01-01|1";
			if (viaHttp) {
				this.http
					.perform(post(update ? "/owners/1/pets/1/edit" : "/owners/1/pets/new").param("name", name)
						.param("birthDate", "2020-01-01")
						.param("type", "cat"))
					.andExpect(status().isFound())
					.andExpect(redirectedUrl("/owners/1"));
			}
			else {
				PetInput input = new PetInput(name, LocalDate.parse("2020-01-01"), 1);
				ServiceResult<Pet> result = update ? this.pets.updatePet(1, 1, input) : this.pets.createPet(1, input);
				assertThat(result.category()).isEqualTo(ResultCategory.SUCCESS);
				assertThat(petRow(result.data())).isEqualTo(expected);
			}
			assertChange(before, "pets|" + id + "|", expected, !update);
		}
		else if (caseId.contains("owner")) {
			String canonicalFirstName = longText ? "A".repeat(31) : unicodeSpace ? "\u2003" : "Alice";
			String firstName = " ".repeat(15) + canonicalFirstName + " ".repeat(15);
			String lastName = longText ? "Z".repeat(31) : unicodeSpace ? "\u2003" : "Zephyr";
			String address = longText ? "A".repeat(256) : unicodeSpace ? "\u2003" : "1 Main St.";
			String city = longText ? "C".repeat(81) : unicodeSpace ? "\u2003" : "Madison";
			int id = update ? 1 : 11;
			String expected = "owners|" + id + "|" + canonicalFirstName + "|" + lastName + "|" + address + "|" + city
					+ "|6085550000";
			if (viaHttp) {
				this.http
					.perform(post(update ? "/owners/1/edit" : "/owners/new").param("firstName", firstName)
						.param("lastName", lastName)
						.param("address", address)
						.param("city", city)
						.param("telephone", "6085550000"))
					.andExpect(status().isFound())
					.andExpect(redirectedUrl("/owners/" + id));
			}
			else {
				OwnerInput input = new OwnerInput(firstName, lastName, address, city, "6085550000");
				ServiceResult<Owner> result = update ? this.owners.updateOwner(1, input)
						: this.owners.createOwner(input);
				assertThat(result.category()).isEqualTo(ResultCategory.SUCCESS);
				assertThat(ownerRow(result.data())).isEqualTo(expected);
			}
			assertChange(before, "owners|" + id + "|", expected, !update);
		}
		else {
			String description = longText ? "D".repeat(256) : "\u2003";
			String expected = "visits|5|7|2026-09-05|" + description;
			if (viaHttp) {
				this.http
					.perform(post("/owners/6/pets/7/visits/new").param("date", "2026-09-05")
						.param("description", "  " + description + "  "))
					.andExpect(status().isFound())
					.andExpect(redirectedUrl("/owners/6"));
			}
			else {
				ServiceResult<Visit> result = this.visits.createVisit(6, 7,
						new VisitInput(LocalDate.parse("2026-09-05"), "  " + description + "  "));
				assertThat(result.category()).isEqualTo(ResultCategory.SUCCESS);
				Visit visit = result.data();
				Integer petId = this.jdbc.queryForObject("SELECT pet_id FROM visits WHERE id = ?", Integer.class,
						visit.getId());
				assertThat(
						"visits|" + visit.getId() + "|" + petId + "|" + visit.getDate() + "|" + visit.getDescription())
					.isEqualTo(expected);
			}
			assertChange(before, "visits|5|", expected, true);
		}
	}

	private String ownerRow(Owner owner) {
		return "owners|" + owner.getId() + "|" + owner.getFirstName() + "|" + owner.getLastName() + "|"
				+ owner.getAddress() + "|" + owner.getCity() + "|" + owner.getTelephone();
	}

	private String petRow(Pet pet) {
		Integer ownerId = this.jdbc.queryForObject("SELECT owner_id FROM pets WHERE id = ?", Integer.class,
				pet.getId());
		return "pets|" + pet.getId() + "|" + ownerId + "|" + pet.getName() + "|" + pet.getBirthDate() + "|"
				+ pet.getType().getId();
	}

	private void assertChange(String before, String prefix, String expected, boolean inserted) {
		String after = state();
		assertThat(after.lines().filter(line -> line.startsWith(prefix)).toList()).containsExactly(expected);
		assertThat(after.lines().filter(line -> !line.startsWith(prefix)).toList())
			.isEqualTo(before.lines().filter(line -> !line.startsWith(prefix)).toList());
		assertThat(after.lines().count() - before.lines().count()).isEqualTo(inserted ? 1 : 0);
	}

	private String state() {
		List<String> queries = List.of("SELECT id, name FROM types ORDER BY id",
				"SELECT id, name FROM specialties ORDER BY id",
				"SELECT id, first_name, last_name FROM vets ORDER BY id",
				"SELECT vet_id, specialty_id FROM vet_specialties ORDER BY vet_id, specialty_id",
				"SELECT id, first_name, last_name, address, city, telephone FROM owners ORDER BY id",
				"SELECT id, owner_id, name, birth_date, type_id FROM pets ORDER BY id",
				"SELECT id, pet_id, visit_date, description FROM visits ORDER BY id");
		List<String> tables = List.of("pet_types", "specialties", "vets", "vet_specialties", "owners", "pets",
				"visits");
		StringBuilder result = new StringBuilder();
		for (int index = 0; index < tables.size(); index++) {
			String table = tables.get(index);
			this.jdbc.query(queries.get(index), rows -> {
				if (!result.isEmpty()) {
					result.append('\n');
				}
				result.append(table);
				for (int column = 1; column <= rows.getMetaData().getColumnCount(); column++) {
					result.append('|').append(rows.getString(column));
				}
			});
		}
		return result.toString();
	}

}
