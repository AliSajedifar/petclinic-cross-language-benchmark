package org.springframework.samples.petclinic.application;

import static org.assertj.core.api.Assertions.assertThat;
import static org.hamcrest.Matchers.aMapWithSize;
import static org.hamcrest.Matchers.contains;
import static org.hamcrest.Matchers.hasSize;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.content;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.header;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.redirectedUrl;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import java.time.LocalDate;
import java.util.List;
import java.util.stream.IntStream;
import java.util.stream.Stream;

import javax.sql.DataSource;

import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.MethodSource;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.webmvc.test.autoconfigure.AutoConfigureMockMvc;
import org.springframework.core.io.ClassPathResource;
import org.springframework.http.MediaType;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.jdbc.datasource.init.ResourceDatabasePopulator;
import org.springframework.samples.petclinic.owner.Owner;
import org.springframework.samples.petclinic.owner.Pet;
import org.springframework.samples.petclinic.owner.Visit;
import org.springframework.samples.petclinic.vet.Vet;
import org.springframework.test.context.jdbc.Sql;
import org.springframework.test.context.jdbc.SqlConfig;
import org.springframework.test.web.servlet.MockMvc;

@SpringBootTest
@AutoConfigureMockMvc
@Sql(scripts = { "classpath:db/h2/schema.sql", "classpath:db/h2/data.sql" },
		config = @SqlConfig(transactionMode = SqlConfig.TransactionMode.ISOLATED))
class ControlledCoreContractTests {

	@Autowired
	private OwnerService ownerService;

	@Autowired
	private PetService petService;

	@Autowired
	private VisitService visitService;

	@Autowired
	private VetService vetService;

	@Autowired
	private JdbcTemplate jdbc;

	@Autowired
	private DataSource dataSource;

	@Autowired
	private MockMvc mockMvc;

	static Stream<String> contractCases() {
		return IntStream.rangeClosed(1, 20).mapToObj(number -> "TC-%02d".formatted(number));
	}

	@ParameterizedTest(name = "{0}")
	@MethodSource("contractCases")
	void conformsToFrozenContract(String caseId) throws Exception {
		switch (caseId) {
			case "TC-01" -> successfulOwnerPrefixSearch();
			case "TC-02" -> sqlWildcardsAreLiteral();
			case "TC-03" -> deterministicOwnerPagination();
			case "TC-04" -> successfulOwnerCreate();
			case "TC-05" -> successfulOwnerUpdate();
			case "TC-06" -> ownerPhoneRequiresAsciiDigits();
			case "TC-07" -> missingResourcesReturnNotFound();
			case "TC-08" -> successfulPetCreate();
			case "TC-09" -> successfulPetUpdate();
			case "TC-10" -> ownerPetMismatchIsNonDisclosing();
			case "TC-11" -> duplicatePetNameIsOwnerLocal();
			case "TC-12" -> futurePetBirthDateIsInvalid();
			case "TC-13" -> petTypeMustExist();
			case "TC-14" -> successfulVisitCreate();
			case "TC-15" -> visitDateMustBeStrictlyFuture();
			case "TC-16" -> visitOwnerPetMismatchHasZeroSideEffects();
			case "TC-17" -> exactVetJsonPage();
			case "TC-18" -> canonicalSeedEquivalence();
			case "TC-19" -> controlledWriteRequiresNoAuthenticationOrCsrf();
			case "TC-20" -> ownersTrailingSlashIsUnmapped();
			default -> throw new AssertionError("Unrecognized contract case " + caseId);
		}
	}

	private void successfulOwnerPrefixSearch() {
		ServiceResult<PageResult<Owner>> result = this.ownerService.searchOwners("Fran", 1);
		assertThat(result.category()).isEqualTo(ResultCategory.SUCCESS);
		assertPage(result.data(), List.of(1), 1, 1, 1);
		assertThat(canonicalState()).isEqualTo(EXPECTED_SEED);
	}

	private void sqlWildcardsAreLiteral() {
		String before = canonicalState();
		for (String prefix : List.of("%", "_", "\\")) {
			ServiceResult<PageResult<Owner>> result = this.ownerService.searchOwners(prefix, 1);
			assertThat(result.category()).isEqualTo(ResultCategory.SUCCESS);
			assertPage(result.data(), List.of(), 0, 1, 0);
			assertThat(canonicalState()).isEqualTo(before);
		}
		assertThat(canonicalState()).isEqualTo(before);
	}

	private void deterministicOwnerPagination() {
		String before = canonicalState();
		List<List<Integer>> expectedIds = List.of(List.of(7, 6, 2, 4, 8), List.of(10, 1, 5, 3, 9), List.of());
		for (int repeat = 0; repeat < 2; repeat++) {
			for (int page = 1; page <= 3; page++) {
				ServiceResult<PageResult<Owner>> result = this.ownerService.searchOwners("", page);
				assertThat(result.category()).isEqualTo(ResultCategory.SUCCESS);
				assertPage(result.data(), expectedIds.get(page - 1), 10, page, 2);
				assertThat(canonicalState()).isEqualTo(before);
			}
		}
	}

	private void successfulOwnerCreate() {
		String before = canonicalState();
		ServiceResult<Owner> result = this.ownerService
			.createOwner(new OwnerInput("  Alice  ", "Zephyr", "  1 Main St.  ", "Madison", "6085550000"));
		assertThat(result.category()).isEqualTo(ResultCategory.SUCCESS);
		assertThat(count("owners")).isEqualTo(11);
		assertThat(result.data().getId()).isEqualTo(11);
		assertThat(result.data().getFirstName()).isEqualTo("Alice");
		assertThat(result.data().getLastName()).isEqualTo("Zephyr");
		assertThat(result.data().getAddress()).isEqualTo("1 Main St.");
		assertThat(result.data().getCity()).isEqualTo("Madison");
		assertThat(result.data().getTelephone()).isEqualTo("6085550000");
		assertOnlyChange(before, "owners|11|", "owners|11|Alice|Zephyr|1 Main St.|Madison|6085550000", true);
	}

	private void successfulOwnerUpdate() {
		String before = canonicalState();
		OwnerInput input = new OwnerInput("George", "Franklin", "111 Liberty St.", "Madison", "6085551023");
		ServiceResult<Owner> result = this.ownerService.updateOwner(1, input);
		assertThat(result.category()).isEqualTo(ResultCategory.SUCCESS);
		assertThat(count("owners")).isEqualTo(10);
		String expected = "owners|1|George|Franklin|111 Liberty St.|Madison|6085551023";
		assertThat(ownerRow(result.data())).isEqualTo(expected);
		assertOnlyChange(before, "owners|1|", expected, false);
	}

	private void ownerPhoneRequiresAsciiDigits() {
		String before = canonicalState();
		OwnerInput input = new OwnerInput("Alice", "Zephyr", "1 Main St.", "Madison", "123456789٠");
		ServiceResult<Owner> result = this.ownerService.createOwner(input);
		assertThat(result.category()).isEqualTo(ResultCategory.VALIDATION_ERROR);
		assertThat(result.field()).isEqualTo("telephone");
		assertThat(count("owners")).isEqualTo(10);
		assertThat(canonicalState()).isEqualTo(before);
	}

	private void missingResourcesReturnNotFound() throws Exception {
		String before = canonicalState();
		assertThat(this.ownerService.getOwner(999).category()).isEqualTo(ResultCategory.NOT_FOUND);
		assertThat(canonicalState()).isEqualTo(before);
		PetInput pet = new PetInput("Ghost", LocalDate.parse("2020-01-01"), 1);
		assertThat(this.petService.updatePet(1, 999, pet).category()).isEqualTo(ResultCategory.NOT_FOUND);
		assertThat(canonicalState()).isEqualTo(before);
		VisitInput visit = new VisitInput(LocalDate.parse("2026-09-05"), "checkup");
		assertThat(this.visitService.createVisit(999, 1, visit).category()).isEqualTo(ResultCategory.NOT_FOUND);
		assertThat(canonicalState()).isEqualTo(before);
		this.mockMvc.perform(get("/owners/999")).andExpect(status().isNotFound());
		assertThat(canonicalState()).isEqualTo(before);
		this.mockMvc
			.perform(post("/owners/1/pets/999/edit").param("name", "Ghost")
				.param("birthDate", "2020-01-01")
				.param("type", "cat"))
			.andExpect(status().isNotFound());
		assertThat(canonicalState()).isEqualTo(before);
		this.mockMvc
			.perform(post("/owners/999/pets/1/visits/new").param("date", "2026-09-05").param("description", "checkup"))
			.andExpect(status().isNotFound());
		assertThat(canonicalState()).isEqualTo(before);
	}

	private void successfulPetCreate() {
		String before = canonicalState();
		PetInput input = new PetInput("Nova", LocalDate.parse("2026-09-04"), 2);
		ServiceResult<Pet> result = this.petService.createPet(1, input);
		assertThat(result.category()).isEqualTo(ResultCategory.SUCCESS);
		assertThat(count("pets")).isEqualTo(14);
		assertThat(result.data().getId()).isEqualTo(14);
		assertThat(result.data().getName()).isEqualTo("Nova");
		assertThat(result.data().getBirthDate()).isEqualTo(LocalDate.parse("2026-09-04"));
		assertThat(result.data().getType().getId()).isEqualTo(2);
		assertThat(queryInteger("SELECT owner_id FROM pets WHERE id = 14")).isEqualTo(1);
		assertOnlyChange(before, "pets|14|", "pets|14|1|Nova|2026-09-04|2", true);
	}

	private void successfulPetUpdate() {
		String before = canonicalState();
		PetInput input = new PetInput("lEO", LocalDate.parse("2010-09-07"), 1);
		ServiceResult<Pet> result = this.petService.updatePet(1, 1, input);
		assertThat(result.category()).isEqualTo(ResultCategory.SUCCESS);
		assertThat(count("pets")).isEqualTo(13);
		String expected = "pets|1|1|lEO|2010-09-07|1";
		assertThat(petRow(result.data())).isEqualTo(expected);
		assertOnlyChange(before, "pets|1|", expected, false);
	}

	private void ownerPetMismatchIsNonDisclosing() throws Exception {
		String before = canonicalState();
		PetInput input = new PetInput("BasilAudit", LocalDate.parse("2012-08-06"), 6);
		ServiceResult<Pet> result = this.petService.updatePet(1, 2, input);
		assertThat(result.category()).isEqualTo(ResultCategory.NOT_FOUND);
		assertThat(result.data()).isNull();
		assertThat(canonicalState()).isEqualTo(before);
		this.mockMvc.perform(get("/owners/1/pets/2/edit"))
			.andExpect(status().isNotFound())
			.andExpect(content().string(""))
			.andExpect(response -> assertThat(response.getModelAndView()).isNull());
		assertThat(canonicalState()).isEqualTo(before);
		this.mockMvc
			.perform(post("/owners/1/pets/2/edit").param("name", "BasilAudit")
				.param("birthDate", "2012-08-06")
				.param("type", "hamster"))
			.andExpect(status().isNotFound())
			.andExpect(content().string(""))
			.andExpect(response -> assertThat(response.getModelAndView()).isNull());
		assertThat(canonicalState()).isEqualTo(before);
	}

	private void duplicatePetNameIsOwnerLocal() {
		String before = canonicalState();
		PetInput input = new PetInput("lEO", LocalDate.parse("2020-01-01"), 1);
		ServiceResult<Pet> result = this.petService.createPet(1, input);
		assertThat(result.category()).isEqualTo(ResultCategory.CONFLICT);
		assertThat(result.field()).isEqualTo("name");
		assertThat(count("pets")).isEqualTo(13);
		assertThat(canonicalState()).isEqualTo(before);
	}

	private void futurePetBirthDateIsInvalid() {
		String before = canonicalState();
		PetInput input = new PetInput("Nova", LocalDate.parse("2026-09-05"), 1);
		ServiceResult<Pet> result = this.petService.createPet(1, input);
		assertThat(result.category()).isEqualTo(ResultCategory.VALIDATION_ERROR);
		assertThat(result.field()).isEqualTo("birthDate");
		assertThat(count("pets")).isEqualTo(13);
		assertThat(canonicalState()).isEqualTo(before);
	}

	private void petTypeMustExist() {
		String before = canonicalState();
		PetInput input = new PetInput("Nova", LocalDate.parse("2026-09-04"), 999);
		ServiceResult<Pet> result = this.petService.createPet(1, input);
		assertThat(result.category()).isEqualTo(ResultCategory.VALIDATION_ERROR);
		assertThat(result.field()).isEqualTo("petTypeId");
		assertThat(count("pets")).isEqualTo(13);
		assertThat(canonicalState()).isEqualTo(before);
	}

	private void successfulVisitCreate() {
		String before = canonicalState();
		VisitInput input = new VisitInput(LocalDate.parse("2026-09-05"), "  checkup  ");
		ServiceResult<Visit> result = this.visitService.createVisit(6, 7, input);
		assertThat(result.category()).isEqualTo(ResultCategory.SUCCESS);
		assertThat(count("visits")).isEqualTo(5);
		assertThat(result.data().getId()).isEqualTo(5);
		assertThat(result.data().getDate()).isEqualTo(LocalDate.parse("2026-09-05"));
		assertThat(result.data().getDescription()).isEqualTo("checkup");
		assertThat(queryInteger("SELECT pet_id FROM visits WHERE id = 5")).isEqualTo(7);
		assertOnlyChange(before, "visits|5|", "visits|5|7|2026-09-05|checkup", true);
	}

	private void visitDateMustBeStrictlyFuture() {
		String before = canonicalState();
		VisitInput input = new VisitInput(LocalDate.parse("2026-09-04"), "checkup");
		ServiceResult<Visit> result = this.visitService.createVisit(6, 7, input);
		assertThat(result.category()).isEqualTo(ResultCategory.VALIDATION_ERROR);
		assertThat(result.field()).isEqualTo("date");
		assertThat(count("visits")).isEqualTo(4);
		assertThat(canonicalState()).isEqualTo(before);
	}

	private void visitOwnerPetMismatchHasZeroSideEffects() throws Exception {
		String before = canonicalState();
		VisitInput input = new VisitInput(LocalDate.parse("2026-09-05"), "checkup");
		ServiceResult<Visit> result = this.visitService.createVisit(1, 2, input);
		assertThat(result.category()).isEqualTo(ResultCategory.NOT_FOUND);
		assertThat(result.data()).isNull();
		this.mockMvc.perform(get("/owners/1/pets/2/visits/new")).andExpect(status().isNotFound());
		this.mockMvc
			.perform(post("/owners/1/pets/2/visits/new").param("date", "2026-09-05").param("description", "checkup"))
			.andExpect(status().isNotFound());
		assertThat(count("visits")).isEqualTo(4);
		assertThat(canonicalState()).isEqualTo(before);
	}

	private void exactVetJsonPage() throws Exception {
		String before = canonicalState();
		ServiceResult<PageResult<Vet>> result = this.vetService.listVets(1);
		assertThat(result.category()).isEqualTo(ResultCategory.SUCCESS);
		assertThat(result.data().items().stream().map(Vet::getId)).containsExactly(1, 3, 6, 2, 4);
		assertThat(result.data().items().get(1).getSpecialties().stream().map(specialty -> specialty.getId()))
			.containsExactly(3, 2);
		assertThat(result.data().items().stream().map(this::vetRow)).containsExactly("1|James|Carter|[]",
				"3|Linda|Douglas|[3:dentistry, 2:surgery]", "6|Sharon|Jenkins|[]", "2|Helen|Leary|[1:radiology]",
				"4|Rafael|Ortega|[2:surgery]");
		assertThat(result.data().totalItems()).isEqualTo(6);
		assertThat(result.data().page()).isEqualTo(1);
		assertThat(result.data().pageSize()).isEqualTo(5);
		assertThat(result.data().totalPages()).isEqualTo(2);
		assertThat(canonicalState()).isEqualTo(before);
		this.mockMvc.perform(get("/vets").param("page", "1").accept(MediaType.APPLICATION_JSON))
			.andExpect(status().isOk())
			.andExpect(content().contentTypeCompatibleWith(MediaType.APPLICATION_JSON))
			.andExpect(jsonPath("$", aMapWithSize(1)))
			.andExpect(jsonPath("$.vetList", hasSize(5)))
			.andExpect(jsonPath("$.vetList[*].id").value(contains(1, 3, 6, 2, 4)))
			.andExpect(
					jsonPath("$.vetList[*].firstName").value(contains("James", "Linda", "Sharon", "Helen", "Rafael")))
			.andExpect(jsonPath("$.vetList[*].lastName")
				.value(contains("Carter", "Douglas", "Jenkins", "Leary", "Ortega")))
			.andExpect(jsonPath("$.vetList[0]", aMapWithSize(4)))
			.andExpect(jsonPath("$.vetList[1]", aMapWithSize(4)))
			.andExpect(jsonPath("$.vetList[2]", aMapWithSize(4)))
			.andExpect(jsonPath("$.vetList[3]", aMapWithSize(4)))
			.andExpect(jsonPath("$.vetList[4]", aMapWithSize(4)))
			.andExpect(jsonPath("$.vetList[0].specialties", hasSize(0)))
			.andExpect(jsonPath("$.vetList[1].specialties[*].id").value(contains(3, 2)))
			.andExpect(jsonPath("$.vetList[1].specialties[*].name").value(contains("dentistry", "surgery")))
			.andExpect(jsonPath("$.vetList[1].specialties[0]", aMapWithSize(2)))
			.andExpect(jsonPath("$.vetList[1].specialties[1]", aMapWithSize(2)))
			.andExpect(jsonPath("$.vetList[2].specialties", hasSize(0)))
			.andExpect(jsonPath("$.vetList[3].specialties[*].id").value(contains(1)))
			.andExpect(jsonPath("$.vetList[3].specialties[*].name").value(contains("radiology")))
			.andExpect(jsonPath("$.vetList[3].specialties[0]", aMapWithSize(2)))
			.andExpect(jsonPath("$.vetList[4].specialties[*].id").value(contains(2)))
			.andExpect(jsonPath("$.vetList[4].specialties[*].name").value(contains("surgery")))
			.andExpect(jsonPath("$.vetList[4].specialties[0]", aMapWithSize(2)));
		assertThat(canonicalState()).isEqualTo(before);
	}

	private void canonicalSeedEquivalence() {
		String first = canonicalState();
		assertThat(first).isEqualTo(EXPECTED_SEED);
		assertThat(count("types")).isEqualTo(6);
		assertThat(count("specialties")).isEqualTo(3);
		assertThat(count("vets")).isEqualTo(6);
		assertThat(count("vet_specialties")).isEqualTo(5);
		assertThat(count("owners")).isEqualTo(10);
		assertThat(count("pets")).isEqualTo(13);
		assertThat(count("visits")).isEqualTo(4);
		resetFixture();
		assertThat(canonicalState()).isEqualTo(first);
	}

	private void controlledWriteRequiresNoAuthenticationOrCsrf() throws Exception {
		String before = canonicalState();
		this.mockMvc
			.perform(post("/owners/new").param("firstName", "Alice")
				.param("lastName", "Zephyr")
				.param("address", "1 Main St.")
				.param("city", "Madison")
				.param("telephone", "6085550000"))
			.andExpect(status().isFound())
			.andExpect(redirectedUrl("/owners/11"))
			.andExpect(header().string("Location", "/owners/11"));
		assertThat(count("owners")).isEqualTo(11);
		assertOnlyChange(before, "owners|11|", "owners|11|Alice|Zephyr|1 Main St.|Madison|6085550000", true);
	}

	private void ownersTrailingSlashIsUnmapped() throws Exception {
		String before = canonicalState();
		this.mockMvc.perform(get("/owners/")).andExpect(status().isNotFound());
		assertThat(canonicalState()).isEqualTo(before);
	}

	private void assertPage(PageResult<Owner> page, List<Integer> ids, long totalItems, int pageNumber,
			int totalPages) {
		assertThat(ownerIds(page)).isEqualTo(ids);
		assertThat(page.totalItems()).isEqualTo(totalItems);
		assertThat(page.page()).isEqualTo(pageNumber);
		assertThat(page.pageSize()).isEqualTo(5);
		assertThat(page.totalPages()).isEqualTo(totalPages);
		for (Owner owner : page.items()) {
			assertThat(ownerRow(owner)).isEqualTo(EXPECTED_SEED.lines()
				.filter(row -> row.startsWith("owners|" + owner.getId() + "|"))
				.findFirst()
				.orElseThrow());
		}
	}

	private List<Integer> ownerIds(PageResult<Owner> page) {
		return page.items().stream().map(Owner::getId).toList();
	}

	private int count(String table) {
		return this.jdbc.queryForObject("SELECT COUNT(*) FROM " + table, Integer.class);
	}

	private int queryInteger(String sql) {
		return this.jdbc.queryForObject(sql, Integer.class);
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

	private String vetRow(Vet vet) {
		return vet.getId() + "|" + vet.getFirstName() + "|" + vet.getLastName() + "|"
				+ vet.getSpecialties()
					.stream()
					.map(specialty -> specialty.getId() + ":" + specialty.getName())
					.toList();
	}

	private void assertOnlyChange(String before, String prefix, String expectedRow, boolean inserted) {
		String after = canonicalState();
		assertThat(after.lines().filter(row -> row.startsWith(prefix)).toList()).containsExactly(expectedRow);
		assertThat(after.lines().filter(row -> !row.startsWith(prefix)).toList())
			.isEqualTo(before.lines().filter(row -> !row.startsWith(prefix)).toList());
		assertThat(after.lines().count() - before.lines().count()).isEqualTo(inserted ? 1 : 0);
	}

	private String canonicalState() {
		StringBuilder state = new StringBuilder();
		appendRows(state, "pet_types", "SELECT id, name FROM types ORDER BY id", 2);
		appendRows(state, "specialties", "SELECT id, name FROM specialties ORDER BY id", 2);
		appendRows(state, "vets", "SELECT id, first_name, last_name FROM vets ORDER BY id", 3);
		appendRows(state, "vet_specialties",
				"SELECT vet_id, specialty_id FROM vet_specialties ORDER BY vet_id, specialty_id", 2);
		appendRows(state, "owners",
				"SELECT id, first_name, last_name, address, city, telephone FROM owners ORDER BY id", 6);
		appendRows(state, "pets", "SELECT id, owner_id, name, birth_date, type_id FROM pets ORDER BY id", 5);
		appendRows(state, "visits", "SELECT id, pet_id, visit_date, description FROM visits ORDER BY id", 4);
		return state.toString();
	}

	private void appendRows(StringBuilder state, String table, String sql, int columns) {
		this.jdbc.query(sql, resultSet -> {
			if (!state.isEmpty()) {
				state.append('\n');
			}
			state.append(table);
			for (int column = 1; column <= columns; column++) {
				state.append('|').append(resultSet.getString(column));
			}
		});
	}

	private void resetFixture() {
		ResourceDatabasePopulator populator = new ResourceDatabasePopulator(new ClassPathResource("db/h2/schema.sql"),
				new ClassPathResource("db/h2/data.sql"));
		populator.execute(this.dataSource);
	}

	static final String EXPECTED_SEED = """
			pet_types|1|cat
			pet_types|2|dog
			pet_types|3|lizard
			pet_types|4|snake
			pet_types|5|bird
			pet_types|6|hamster
			specialties|1|radiology
			specialties|2|surgery
			specialties|3|dentistry
			vets|1|James|Carter
			vets|2|Helen|Leary
			vets|3|Linda|Douglas
			vets|4|Rafael|Ortega
			vets|5|Henry|Stevens
			vets|6|Sharon|Jenkins
			vet_specialties|2|1
			vet_specialties|3|2
			vet_specialties|3|3
			vet_specialties|4|2
			vet_specialties|5|1
			owners|1|George|Franklin|110 W. Liberty St.|Madison|6085551023
			owners|2|Betty|Davis|638 Cardinal Ave.|Sun Prairie|6085551749
			owners|3|Eduardo|Rodriquez|2693 Commerce St.|McFarland|6085558763
			owners|4|Harold|Davis|563 Friendly St.|Windsor|6085553198
			owners|5|Peter|McTavish|2387 S. Fair Way|Madison|6085552765
			owners|6|Jean|Coleman|105 N. Lake St.|Monona|6085552654
			owners|7|Jeff|Black|1450 Oak Blvd.|Monona|6085555387
			owners|8|Maria|Escobito|345 Maple St.|Madison|6085557683
			owners|9|David|Schroeder|2749 Blackhawk Trail|Madison|6085559435
			owners|10|Carlos|Estaban|2335 Independence La.|Waunakee|6085555487
			pets|1|1|Leo|2010-09-07|1
			pets|2|2|Basil|2012-08-06|6
			pets|3|3|Rosy|2011-04-17|2
			pets|4|3|Jewel|2010-03-07|2
			pets|5|4|Iggy|2010-11-30|3
			pets|6|5|George|2010-01-20|4
			pets|7|6|Samantha|2012-09-04|1
			pets|8|6|Max|2012-09-04|1
			pets|9|7|Lucky|2011-08-06|5
			pets|10|8|Mulligan|2007-02-24|2
			pets|11|9|Freddy|2010-03-09|5
			pets|12|10|Lucky|2010-06-24|2
			pets|13|10|Sly|2012-06-08|1
			visits|1|7|2013-01-01|rabies shot
			visits|2|8|2013-01-02|rabies shot
			visits|3|8|2013-01-03|neutered
			visits|4|7|2013-01-04|spayed""";

}
