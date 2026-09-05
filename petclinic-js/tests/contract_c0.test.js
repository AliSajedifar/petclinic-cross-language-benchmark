const test = require("node:test");
const assert = require("node:assert/strict");

const OwnerService = require("../src/services/OwnerService");
const PetService = require("../src/services/PetService");
const VisitService = require("../src/services/VisitService");
const VetService = require("../src/services/VetService");
const {
  configureStrictOwnerRouting,
  createOwnerHandlers,
  matchesOwnersCollectionPath,
  registerOwnerCollectionRoute,
} = require("../src/routes/owners");
const { createVetHandlers } = require("../src/routes/vets");
const { fixedClock } = require("../src/validators");
const authoritativeSeed = require("./support/authoritative_seed_v1.json");
const MemoryStore = require("./support/MemoryStore");
const { invoke } = require("./support/httpHarness");

function createContext() {
  const store = new MemoryStore();
  const ownerService = new OwnerService(store, fixedClock);
  const petService = new PetService(store, fixedClock);
  const visitService = new VisitService(store, fixedClock);
  const vetService = new VetService(store, fixedClock);
  const dependencies = { store, ownerService, petService, visitService, vetService };
  return {
    ...dependencies,
    ownerHandlers: createOwnerHandlers(dependencies),
    vetHandlers: createVetHandlers(dependencies),
  };
}

function itemIds(result) {
  return result.data.items.map((item) => item.id);
}

function assertUnchanged(store, before) {
  assert.deepStrictEqual(store.canonicalState(), before);
}

const cases = [
  {
    id: "TC-01",
    name: "successful_owner_prefix_search",
    run({ store, ownerService }) {
      const before = store.canonicalState();
      const result = ownerService.searchOwners("Fran", 1);
      assert.strictEqual(result.category, "SUCCESS");
      assert.deepStrictEqual(itemIds(result), [1]);
      assert.deepStrictEqual(
        {
          totalItems: result.data.totalItems,
          page: result.data.page,
          pageSize: result.data.pageSize,
          totalPages: result.data.totalPages,
        },
        { totalItems: 1, page: 1, pageSize: 5, totalPages: 1 }
      );
      assertUnchanged(store, before);
    },
  },
  {
    id: "TC-02",
    name: "sql_wildcards_are_literal_prefix_characters",
    run({ store, ownerService }) {
      const before = store.canonicalState();
      const results = ["%", "_", "\\"].map((prefix) => ownerService.searchOwners(prefix, 1));
      assert.deepStrictEqual(results.map((result) => result.category), [
        "SUCCESS",
        "SUCCESS",
        "SUCCESS",
      ]);
      assert.deepStrictEqual(results.map(itemIds), [[], [], []]);
      assertUnchanged(store, before);
    },
  },
  {
    id: "TC-03",
    name: "deterministic_owner_pagination",
    run({ ownerService }) {
      const first = ownerService.searchOwners("", 1);
      const second = ownerService.searchOwners("", 2);
      const third = ownerService.searchOwners("", 3);
      assert.deepStrictEqual([itemIds(first), itemIds(second), itemIds(third)], [
        [7, 6, 2, 4, 8],
        [10, 1, 5, 3, 9],
        [],
      ]);
      for (const result of [first, second, third]) {
        assert.strictEqual(result.category, "SUCCESS");
        assert.strictEqual(result.data.totalItems, 10);
        assert.strictEqual(result.data.pageSize, 5);
        assert.strictEqual(result.data.totalPages, 2);
      }
      assert.deepStrictEqual(itemIds(ownerService.searchOwners("", 1)), itemIds(first));
      assert.deepStrictEqual(itemIds(ownerService.searchOwners("", 2)), itemIds(second));
    },
  },
  {
    id: "TC-04",
    name: "successful_owner_create",
    run({ store, ownerService }) {
      const result = ownerService.createOwner({
        firstName: "  Alice  ",
        lastName: "Zephyr",
        address: "  1 Main St.  ",
        city: "Madison",
        telephone: "6085550000",
      });
      assert.strictEqual(result.category, "SUCCESS");
      assert.strictEqual(store.state.owners.length, 11);
      assert.deepStrictEqual(store.state.owners.at(-1), {
        id: 11,
        firstName: "Alice",
        lastName: "Zephyr",
        address: "1 Main St.",
        city: "Madison",
        telephone: "6085550000",
      });
    },
  },
  {
    id: "TC-05",
    name: "successful_owner_update",
    run({ store, ownerService }) {
      const expected = store.canonicalState();
      expected.owners[0].address = "111 Liberty St.";
      const result = ownerService.updateOwner(1, {
        firstName: "George",
        lastName: "Franklin",
        address: "111 Liberty St.",
        city: "Madison",
        telephone: "6085551023",
      });
      assert.strictEqual(result.category, "SUCCESS");
      assert.strictEqual(store.state.owners.length, 10);
      assert.deepStrictEqual(store.canonicalState(), expected);
    },
  },
  {
    id: "TC-06",
    name: "owner_phone_requires_ascii_digits",
    run({ store, ownerService }) {
      const before = store.canonicalState();
      const result = ownerService.createOwner({
        firstName: "Alice",
        lastName: "Zephyr",
        address: "1 Main St.",
        city: "Madison",
        telephone: "123456789٠",
      });
      assert.strictEqual(result.category, "VALIDATION_ERROR");
      assert.strictEqual(result.field, "telephone");
      assertUnchanged(store, before);
    },
  },
  {
    id: "TC-07",
    name: "missing_resources_return_not_found",
    run({ store, ownerService, petService, visitService, ownerHandlers }) {
      const before = store.canonicalState();
      const results = [
        ownerService.getOwner(999),
        petService.updatePet(1, 999, {
          name: "Ghost",
          birthDate: "2020-01-01",
          petTypeId: 1,
        }),
        visitService.createVisit(999, 1, { date: "2026-09-05", description: "checkup" }),
      ];
      assert.deepStrictEqual(results.map((result) => result.category), [
        "NOT_FOUND",
        "NOT_FOUND",
        "NOT_FOUND",
      ]);
      const responses = [
        invoke(ownerHandlers.ownerDetails, { params: { ownerId: "999" } }),
        invoke(ownerHandlers.updatePet, {
          params: { ownerId: "1", petId: "999" },
          body: { name: "Ghost", birth_date: "2020-01-01", type_id: "1" },
        }),
        invoke(ownerHandlers.createVisit, {
          params: { ownerId: "999", petId: "1" },
          body: { visit_date: "2026-09-05", description: "checkup" },
        }),
      ];
      assert.deepStrictEqual(responses.map((response) => response.statusCode), [404, 404, 404]);
      assertUnchanged(store, before);
    },
  },
  {
    id: "TC-08",
    name: "successful_pet_create",
    run({ store, petService }) {
      const result = petService.createPet(1, {
        name: "Nova",
        birthDate: "2026-09-04",
        petTypeId: 2,
      });
      assert.strictEqual(result.category, "SUCCESS");
      assert.strictEqual(store.state.pets.length, 14);
      assert.deepStrictEqual(store.state.pets.at(-1), {
        id: 14,
        ownerId: 1,
        name: "Nova",
        birthDate: "2026-09-04",
        petTypeId: 2,
      });
    },
  },
  {
    id: "TC-09",
    name: "successful_pet_update",
    run({ store, petService }) {
      const expected = store.canonicalState();
      expected.pets[0].name = "lEO";
      const result = petService.updatePet(1, 1, {
        name: "lEO",
        birthDate: "2010-09-07",
        petTypeId: 1,
      });
      assert.strictEqual(result.category, "SUCCESS");
      assert.strictEqual(store.state.pets.length, 13);
      assert.deepStrictEqual(store.canonicalState(), expected);
    },
  },
  {
    id: "TC-10",
    name: "owner_pet_mismatch_is_non_disclosing_and_side_effect_free",
    run({ store, petService, ownerHandlers }) {
      const before = store.canonicalState();
      const input = { name: "BasilAudit", birthDate: "2012-08-06", petTypeId: 6 };
      const result = petService.updatePet(1, 2, input);
      assert.strictEqual(result.category, "NOT_FOUND");
      assert.strictEqual(result.data, null);
      const getResponse = invoke(ownerHandlers.showEditPet, {
        params: { ownerId: "1", petId: "2" },
      });
      const postResponse = invoke(ownerHandlers.updatePet, {
        params: { ownerId: "1", petId: "2" },
        body: { name: input.name, birth_date: input.birthDate, type_id: "6" },
      });
      assert.deepStrictEqual([getResponse.statusCode, postResponse.statusCode], [404, 404]);
      assert.doesNotMatch(JSON.stringify(getResponse.viewData), /Basil/);
      assert.doesNotMatch(JSON.stringify(postResponse.viewData), /Basil/);
      assertUnchanged(store, before);
    },
  },
  {
    id: "TC-11",
    name: "duplicate_pet_name_is_owner_local_and_case_insensitive",
    run({ store, petService }) {
      const before = store.canonicalState();
      const result = petService.createPet(1, {
        name: "lEO",
        birthDate: "2020-01-01",
        petTypeId: 1,
      });
      assert.strictEqual(result.category, "CONFLICT");
      assert.strictEqual(result.field, "name");
      assertUnchanged(store, before);
    },
  },
  {
    id: "TC-12",
    name: "future_pet_birth_date_is_invalid",
    run({ store, petService }) {
      const before = store.canonicalState();
      const result = petService.createPet(1, {
        name: "Nova",
        birthDate: "2026-09-05",
        petTypeId: 1,
      });
      assert.strictEqual(result.category, "VALIDATION_ERROR");
      assert.strictEqual(result.field, "birthDate");
      assertUnchanged(store, before);
    },
  },
  {
    id: "TC-13",
    name: "pet_type_must_exist",
    run({ store, petService }) {
      const before = store.canonicalState();
      const result = petService.createPet(1, {
        name: "Nova",
        birthDate: "2026-09-04",
        petTypeId: 999,
      });
      assert.strictEqual(result.category, "VALIDATION_ERROR");
      assert.strictEqual(result.field, "petTypeId");
      assertUnchanged(store, before);
    },
  },
  {
    id: "TC-14",
    name: "successful_visit_create",
    run({ store, visitService }) {
      const result = visitService.createVisit(6, 7, {
        date: "2026-09-05",
        description: "  checkup  ",
      });
      assert.strictEqual(result.category, "SUCCESS");
      assert.strictEqual(store.state.visits.length, 5);
      assert.deepStrictEqual(store.state.visits.at(-1), {
        id: 5,
        petId: 7,
        date: "2026-09-05",
        description: "checkup",
      });
    },
  },
  {
    id: "TC-15",
    name: "visit_date_must_be_strictly_future",
    run({ store, visitService }) {
      const before = store.canonicalState();
      const result = visitService.createVisit(6, 7, {
        date: "2026-09-04",
        description: "checkup",
      });
      assert.strictEqual(result.category, "VALIDATION_ERROR");
      assert.strictEqual(result.field, "date");
      assertUnchanged(store, before);
    },
  },
  {
    id: "TC-16",
    name: "visit_owner_pet_mismatch_has_zero_side_effects",
    run({ store, visitService, ownerHandlers }) {
      const before = store.canonicalState();
      const input = { date: "2026-09-05", description: "checkup" };
      const result = visitService.createVisit(1, 2, input);
      assert.strictEqual(result.category, "NOT_FOUND");
      assert.strictEqual(result.data, null);
      const getResponse = invoke(ownerHandlers.showNewVisit, {
        params: { ownerId: "1", petId: "2" },
      });
      const postResponse = invoke(ownerHandlers.createVisit, {
        params: { ownerId: "1", petId: "2" },
        body: { visit_date: input.date, description: input.description },
      });
      assert.deepStrictEqual([getResponse.statusCode, postResponse.statusCode], [404, 404]);
      assert.doesNotMatch(JSON.stringify(getResponse.viewData), /Basil/);
      assert.doesNotMatch(JSON.stringify(postResponse.viewData), /Basil/);
      assertUnchanged(store, before);
    },
  },
  {
    id: "TC-17",
    name: "exact_vet_json_page",
    run({ vetService, vetHandlers }) {
      const result = vetService.listVets(1);
      assert.strictEqual(result.category, "SUCCESS");
      assert.deepStrictEqual(itemIds(result), [1, 3, 6, 2, 4]);
      const response = invoke(vetHandlers.listVetsJson, { query: { page: "1" } });
      assert.strictEqual(response.statusCode, 200);
      assert.strictEqual(response.headers["content-type"], "application/json");
      assert.deepStrictEqual(response.body, {
        vetList: [
          { id: 1, firstName: "James", lastName: "Carter", specialties: [] },
          {
            id: 3,
            firstName: "Linda",
            lastName: "Douglas",
            specialties: [
              { id: 3, name: "dentistry" },
              { id: 2, name: "surgery" },
            ],
          },
          { id: 6, firstName: "Sharon", lastName: "Jenkins", specialties: [] },
          {
            id: 2,
            firstName: "Helen",
            lastName: "Leary",
            specialties: [{ id: 1, name: "radiology" }],
          },
          {
            id: 4,
            firstName: "Rafael",
            lastName: "Ortega",
            specialties: [{ id: 2, name: "surgery" }],
          },
        ],
      });
    },
  },
  {
    id: "TC-18",
    name: "canonical_seed_equivalence",
    run({ store }) {
      const first = store.canonicalState();
      assert.deepStrictEqual(first, authoritativeSeed, "TC-18 authoritative row equality: first reset");
      assert.deepStrictEqual([store.nextOwnerId, store.nextPetId, store.nextVisitId], [11, 14, 5]);
      assert.deepStrictEqual(
        {
          pet_types: first.pet_types.length,
          specialties: first.specialties.length,
          vets: first.vets.length,
          vet_specialties: first.vet_specialties.length,
          owners: first.owners.length,
          pets: first.pets.length,
          visits: first.visits.length,
        },
        {
          pet_types: 6,
          specialties: 3,
          vets: 6,
          vet_specialties: 5,
          owners: 10,
          pets: 13,
          visits: 4,
        }
      );
      store.reset();
      assert.deepStrictEqual(
        store.canonicalState(), authoritativeSeed, "TC-18 authoritative row equality: second reset"
      );
      assert.deepStrictEqual([store.nextOwnerId, store.nextPetId, store.nextVisitId], [11, 14, 5]);
    },
  },
  {
    id: "TC-19",
    name: "controlled_write_requires_no_authentication_or_csrf",
    run({ store, ownerHandlers }) {
      const response = invoke(ownerHandlers.createOwner, {
        body: {
          first_name: "Alice",
          last_name: "Zephyr",
          address: "1 Main St.",
          city: "Madison",
          telephone: "6085550000",
        },
      });
      assert.strictEqual(response.statusCode, 302);
      assert.strictEqual(response.headers.location, "/owners/11");
      assert.strictEqual(store.state.owners.length, 11);
      assert.strictEqual(store.state.owners.at(-1).id, 11);
    },
  },
  {
    id: "TC-20",
    name: "owners_trailing_slash_is_unmapped",
    run({ store }) {
      const before = store.canonicalState();
      const registrations = [];
      const settings = {};
      const app = {
        get(path) {
          registrations.push(path);
        },
        set(name, value) {
          settings[name] = value;
        },
      };
      configureStrictOwnerRouting(app);
      registerOwnerCollectionRoute(app, function ownerListAdapter() {});
      assert.strictEqual(settings["strict routing"], true);
      assert.deepStrictEqual(registrations, ["/owners"]);
      assert.strictEqual(matchesOwnersCollectionPath("/owners"), true);
      assert.strictEqual(matchesOwnersCollectionPath("/owners/"), false);
      assertUnchanged(store, before);
    },
  },
];

for (const contractCase of cases) {
  test(`${contractCase.id} ${contractCase.name}`, () => {
    contractCase.run(createContext());
  });
}
