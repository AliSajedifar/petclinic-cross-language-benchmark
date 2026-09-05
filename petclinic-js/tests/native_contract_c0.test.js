const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("fs");
const os = require("os");
const path = require("path");
const request = require("supertest");
const authoritativeSeed = require("./support/authoritative_seed_v1.json");

const PROJECT_ROOT = path.resolve(__dirname, "..");
const SOURCE_ROOT = path.join(PROJECT_ROOT, "src") + path.sep;

function clearApplicationModules() {
  for (const modulePath of Object.keys(require.cache)) {
    if (modulePath.startsWith(SOURCE_ROOT) || modulePath === path.join(PROJECT_ROOT, "seed.js")) {
      delete require.cache[modulePath];
    }
  }
}

function canonicalState(database) {
  return {
    pet_types: database
      .prepare("SELECT id, name FROM pet_types ORDER BY id")
      .all()
      .map((row) => ({ id: row.id, name: row.name })),
    specialties: database
      .prepare("SELECT id, name FROM specialties ORDER BY id")
      .all()
      .map((row) => ({ id: row.id, name: row.name })),
    vets: database
      .prepare("SELECT id, first_name, last_name FROM vets ORDER BY id")
      .all()
      .map((row) => ({ id: row.id, firstName: row.first_name, lastName: row.last_name })),
    vet_specialties: database
      .prepare("SELECT vet_id, specialty_id FROM vet_specialties ORDER BY vet_id, specialty_id")
      .all()
      .map((row) => ({ vetId: row.vet_id, specialtyId: row.specialty_id })),
    owners: database
      .prepare(
        "SELECT id, first_name, last_name, address, city, telephone FROM owners ORDER BY id"
      )
      .all()
      .map((row) => ({
        id: row.id,
        firstName: row.first_name,
        lastName: row.last_name,
        address: row.address,
        city: row.city,
        telephone: row.telephone,
      })),
    pets: database
      .prepare("SELECT id, owner_id, name, birth_date, type_id FROM pets ORDER BY id")
      .all()
      .map((row) => ({
        id: row.id,
        ownerId: row.owner_id,
        name: row.name,
        birthDate: row.birth_date,
        petTypeId: row.type_id,
      })),
    visits: database
      .prepare("SELECT id, pet_id, visit_date, description FROM visits ORDER BY id")
      .all()
      .map((row) => ({
        id: row.id,
        petId: row.pet_id,
        date: row.visit_date,
        description: row.description,
      })),
  };
}

function generatedIdState(database) {
  return database
    .prepare("SELECT name, seq FROM sqlite_sequence ORDER BY name")
    .all()
    .map((row) => ({ name: row.name, seq: row.seq }));
}

function createContext(t) {
  const tempDirectory = fs.mkdtempSync(path.join(os.tmpdir(), "petclinic-native-c0-"));
  const databasePath = path.join(tempDirectory, "contract.db");
  process.env.DATABASE_PATH = databasePath;
  clearApplicationModules();

  const createApp = require("../src/app");
  const database = require("../src/db");
  const resetDatabase = require("../seed");
  const SqliteStore = require("../src/persistence/SqliteStore");
  const OwnerService = require("../src/services/OwnerService");
  const PetService = require("../src/services/PetService");
  const VisitService = require("../src/services/VisitService");
  const VetService = require("../src/services/VetService");
  const { fixedClock } = require("../src/validators");

  resetDatabase(database);
  const store = new SqliteStore(database);
  const context = {
    app: createApp(),
    database,
    resetDatabase,
    store,
    ownerService: new OwnerService(store, fixedClock),
    petService: new PetService(store, fixedClock),
    visitService: new VisitService(store, fixedClock),
    vetService: new VetService(store, fixedClock),
  };

  t.after(() => {
    try {
      database.close();
    } finally {
      delete process.env.DATABASE_PATH;
      fs.rmSync(tempDirectory, { recursive: true, force: true });
    }
  });
  return context;
}

function itemIds(result) {
  return result.data.items.map((item) => item.id);
}

function assertUnchanged(database, before) {
  assert.deepStrictEqual(canonicalState(database), before);
}

function cloneState(state) {
  return structuredClone(state);
}

test("TC-01 native successful owner prefix search", (t) => {
  const { database, ownerService } = createContext(t);
  const before = canonicalState(database);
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
  assertUnchanged(database, before);
});

test("TC-02 native SQL wildcard characters are literal", (t) => {
  const { database, ownerService } = createContext(t);
  const before = canonicalState(database);
  const results = ["%", "_", "\\"].map((prefix) => ownerService.searchOwners(prefix, 1));
  assert.deepStrictEqual(results.map((result) => result.category), [
    "SUCCESS",
    "SUCCESS",
    "SUCCESS",
  ]);
  assert.deepStrictEqual(results.map(itemIds), [[], [], []]);
  assertUnchanged(database, before);
});

test("TC-03 native owner pagination is deterministic", (t) => {
  const { database, ownerService } = createContext(t);
  const before = canonicalState(database);
  const pages = [1, 2, 3].map((page) => ownerService.searchOwners("", page));
  assert.deepStrictEqual(pages.map(itemIds), [
    [7, 6, 2, 4, 8],
    [10, 1, 5, 3, 9],
    [],
  ]);
  for (const [index, result] of pages.entries()) {
    assert.strictEqual(result.category, "SUCCESS");
    assert.deepStrictEqual(
      {
        totalItems: result.data.totalItems,
        page: result.data.page,
        pageSize: result.data.pageSize,
        totalPages: result.data.totalPages,
      },
      { totalItems: 10, page: index + 1, pageSize: 5, totalPages: 2 }
    );
  }
  assert.deepStrictEqual(itemIds(ownerService.searchOwners("", 1)), itemIds(pages[0]));
  assert.deepStrictEqual(itemIds(ownerService.searchOwners("", 2)), itemIds(pages[1]));
  assertUnchanged(database, before);
});

test("TC-04 native successful owner create", (t) => {
  const { database, ownerService } = createContext(t);
  const expected = cloneState(canonicalState(database));
  expected.owners.push({
    id: 11,
    firstName: "Alice",
    lastName: "Zephyr",
    address: "1 Main St.",
    city: "Madison",
    telephone: "6085550000",
  });
  const result = ownerService.createOwner({
    firstName: "  Alice  ",
    lastName: "Zephyr",
    address: "  1 Main St.  ",
    city: "Madison",
    telephone: "6085550000",
  });
  assert.strictEqual(result.category, "SUCCESS");
  assert.strictEqual(result.data.id, 11);
  assert.deepStrictEqual(canonicalState(database), expected);
});

test("TC-05 native successful owner update", (t) => {
  const { database, ownerService } = createContext(t);
  const expected = cloneState(canonicalState(database));
  expected.owners[0].address = "111 Liberty St.";
  const result = ownerService.updateOwner(1, {
    firstName: "George",
    lastName: "Franklin",
    address: "111 Liberty St.",
    city: "Madison",
    telephone: "6085551023",
  });
  assert.strictEqual(result.category, "SUCCESS");
  assert.deepStrictEqual(canonicalState(database), expected);
});

test("TC-06 native owner phone requires ten ASCII digits", (t) => {
  const { database, ownerService } = createContext(t);
  const before = canonicalState(database);
  const result = ownerService.createOwner({
    firstName: "Alice",
    lastName: "Zephyr",
    address: "1 Main St.",
    city: "Madison",
    telephone: "123456789٠",
  });
  assert.strictEqual(result.category, "VALIDATION_ERROR");
  assert.strictEqual(result.field, "telephone");
  assertUnchanged(database, before);
});

test("TC-07 native missing resources return HTTP 404 without mutation", async (t) => {
  const { app, database, ownerService, petService, visitService } = createContext(t);
  const before = canonicalState(database);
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
    await request(app).get("/owners/999"),
    await request(app).post("/owners/1/pets/999/edit").type("form").send({
      name: "Ghost",
      birth_date: "2020-01-01",
      type_id: "1",
    }),
    await request(app).post("/owners/999/pets/1/visits/new").type("form").send({
      visit_date: "2026-09-05",
      description: "checkup",
    }),
  ];
  assert.deepStrictEqual(responses.map((response) => response.status), [404, 404, 404]);
  assertUnchanged(database, before);
});

test("TC-08 native successful pet create", (t) => {
  const { database, petService } = createContext(t);
  const expected = cloneState(canonicalState(database));
  expected.pets.push({
    id: 14,
    ownerId: 1,
    name: "Nova",
    birthDate: "2026-09-04",
    petTypeId: 2,
  });
  const result = petService.createPet(1, {
    name: "Nova",
    birthDate: "2026-09-04",
    petTypeId: 2,
  });
  assert.strictEqual(result.category, "SUCCESS");
  assert.strictEqual(result.data.id, 14);
  assert.deepStrictEqual(canonicalState(database), expected);
});

test("TC-09 native successful self-exempt pet update", (t) => {
  const { database, petService } = createContext(t);
  const expected = cloneState(canonicalState(database));
  expected.pets[0].name = "lEO";
  const result = petService.updatePet(1, 1, {
    name: "lEO",
    birthDate: "2010-09-07",
    petTypeId: 1,
  });
  assert.strictEqual(result.category, "SUCCESS");
  assert.deepStrictEqual(canonicalState(database), expected);
});

test("TC-10 native owner-pet mismatch is non-disclosing and side-effect free", async (t) => {
  const { app, database, petService } = createContext(t);
  const before = canonicalState(database);
  const result = petService.updatePet(1, 2, {
    name: "BasilAudit",
    birthDate: "2012-08-06",
    petTypeId: 6,
  });
  assert.strictEqual(result.category, "NOT_FOUND");
  assert.strictEqual(result.data, null);
  const getResponse = await request(app).get("/owners/1/pets/2/edit");
  const postResponse = await request(app)
    .post("/owners/1/pets/2/edit")
    .type("form")
    .send({ name: "BasilAudit", birth_date: "2012-08-06", type_id: "6" });
  assert.deepStrictEqual([getResponse.status, postResponse.status], [404, 404]);
  assert.doesNotMatch(getResponse.text, /Basil|2012-08-06|hamster/i);
  assert.doesNotMatch(postResponse.text, /Basil|2012-08-06|hamster/i);
  assertUnchanged(database, before);
});

test("TC-11 native duplicate pet name is owner-local and case-insensitive", (t) => {
  const { database, petService } = createContext(t);
  const before = canonicalState(database);
  const result = petService.createPet(1, {
    name: "lEO",
    birthDate: "2020-01-01",
    petTypeId: 1,
  });
  assert.strictEqual(result.category, "CONFLICT");
  assert.strictEqual(result.field, "name");
  assertUnchanged(database, before);
});

test("TC-12 native future pet birth date is invalid", (t) => {
  const { database, petService } = createContext(t);
  const before = canonicalState(database);
  const result = petService.createPet(1, {
    name: "Nova",
    birthDate: "2026-09-05",
    petTypeId: 1,
  });
  assert.strictEqual(result.category, "VALIDATION_ERROR");
  assert.strictEqual(result.field, "birthDate");
  assertUnchanged(database, before);
});

test("TC-13 native pet type must exist", (t) => {
  const { database, petService } = createContext(t);
  const before = canonicalState(database);
  const result = petService.createPet(1, {
    name: "Nova",
    birthDate: "2026-09-04",
    petTypeId: 999,
  });
  assert.strictEqual(result.category, "VALIDATION_ERROR");
  assert.strictEqual(result.field, "petTypeId");
  assertUnchanged(database, before);
});

test("TC-14 native successful visit create", (t) => {
  const { database, visitService } = createContext(t);
  const expected = cloneState(canonicalState(database));
  expected.visits.push({
    id: 5,
    petId: 7,
    date: "2026-09-05",
    description: "checkup",
  });
  const result = visitService.createVisit(6, 7, {
    date: "2026-09-05",
    description: "  checkup  ",
  });
  assert.strictEqual(result.category, "SUCCESS");
  assert.strictEqual(result.data.id, 5);
  assert.deepStrictEqual(canonicalState(database), expected);
});

test("TC-15 native visit date must be strictly future", (t) => {
  const { database, visitService } = createContext(t);
  const before = canonicalState(database);
  const result = visitService.createVisit(6, 7, {
    date: "2026-09-04",
    description: "checkup",
  });
  assert.strictEqual(result.category, "VALIDATION_ERROR");
  assert.strictEqual(result.field, "date");
  assertUnchanged(database, before);
});

test("TC-16 native visit owner-pet mismatch has zero side effects", async (t) => {
  const { app, database, visitService } = createContext(t);
  const before = canonicalState(database);
  const result = visitService.createVisit(1, 2, {
    date: "2026-09-05",
    description: "checkup",
  });
  assert.strictEqual(result.category, "NOT_FOUND");
  assert.strictEqual(result.data, null);
  const getResponse = await request(app).get("/owners/1/pets/2/visits/new");
  const postResponse = await request(app)
    .post("/owners/1/pets/2/visits/new")
    .type("form")
    .send({ visit_date: "2026-09-05", description: "checkup" });
  assert.deepStrictEqual([getResponse.status, postResponse.status], [404, 404]);
  assert.doesNotMatch(getResponse.text, /Basil|2012-08-06|hamster/i);
  assert.doesNotMatch(postResponse.text, /Basil|2012-08-06|hamster/i);
  assertUnchanged(database, before);
});

test("TC-17 native vet JSON page has the exact closed projection", async (t) => {
  const { app, database, vetService } = createContext(t);
  const before = canonicalState(database);
  const result = vetService.listVets(1);
  assert.strictEqual(result.category, "SUCCESS");
  assert.deepStrictEqual(itemIds(result), [1, 3, 6, 2, 4]);
  const response = await request(app).get("/vets?page=1");
  assert.strictEqual(response.status, 200);
  assert.match(response.headers["content-type"], /^application\/json(?:;\s*charset=[^;]+)?$/i);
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
  assertUnchanged(database, before);
});

test("TC-18 native seed reset is exact and resets generated IDs", (t) => {
  const { database, resetDatabase } = createContext(t);
  const first = canonicalState(database);
  const firstIds = generatedIdState(database);
  assert.deepStrictEqual(first, authoritativeSeed, "TC-18 authoritative row equality: first reset");
  assert.deepStrictEqual(
    Object.fromEntries(Object.entries(first).map(([table, rows]) => [table, rows.length])),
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
  assert.deepStrictEqual(firstIds, [
    { name: "owners", seq: 10 },
    { name: "pet_types", seq: 6 },
    { name: "pets", seq: 13 },
    { name: "specialties", seq: 3 },
    { name: "vets", seq: 6 },
    { name: "visits", seq: 4 },
  ]);
  resetDatabase(database);
  assert.deepStrictEqual(
    canonicalState(database), authoritativeSeed, "TC-18 authoritative row equality: second reset"
  );
  assert.deepStrictEqual(generatedIdState(database), firstIds);
});

test("TC-19 native controlled POST needs no auth, cookie, or CSRF token", async (t) => {
  const { app, database } = createContext(t);
  const expected = cloneState(canonicalState(database));
  expected.owners.push({
    id: 11,
    firstName: "Alice",
    lastName: "Zephyr",
    address: "1 Main St.",
    city: "Madison",
    telephone: "6085550000",
  });
  const response = await request(app).post("/owners/new").type("form").send({
    first_name: "Alice",
    last_name: "Zephyr",
    address: "1 Main St.",
    city: "Madison",
    telephone: "6085550000",
  });
  assert.strictEqual(response.status, 302);
  assert.strictEqual(response.headers.location, "/owners/11");
  assert.deepStrictEqual(canonicalState(database), expected);
});

test("TC-20 native owners trailing slash is unmapped", async (t) => {
  const { app, database } = createContext(t);
  const before = canonicalState(database);
  const response = await request(app).get("/owners/");
  assert.strictEqual(response.status, 404);
  assertUnchanged(database, before);
});

// Supplementary readiness regressions; these do not add or redefine canonical TC cases.
function canonicalPet(pet) {
  return {
    id: pet.id, ownerId: pet.ownerId, name: pet.name,
    birthDate: pet.birthDate, petTypeId: pet.typeId,
  };
}

function canonicalOwner(owner) {
  return {
    id: owner.id, firstName: owner.firstName, lastName: owner.lastName,
    address: owner.address, city: owner.city, telephone: owner.telephone,
  };
}

test("R-01 native created Pet preserves the new identity under ASCII folding", (t) => {
  const { database, petService } = createContext(t);
  const before = canonicalState(database);
  assert.deepStrictEqual(before, authoritativeSeed);
  const target = { id: 14, ownerId: 4, name: "\u0131ggy", birthDate: "2020-01-01", petTypeId: 1 };
  const expected = cloneState(before);
  expected.pets.push(target);
  const result = petService.createPet(4, { name: "\u0131ggy", birthDate: "2020-01-01", petTypeId: 1 });
  assert.strictEqual(result.category, "SUCCESS");
  assert.deepStrictEqual(canonicalPet(result.data), target);
  assert.deepStrictEqual(canonicalState(database), expected);
});

const paddedPetInput = { name: " ".repeat(15) + "Nova" + " ".repeat(15), birthDate: "2020-01-01", petTypeId: 1 };
const paddedOwnerInput = {
  firstName: " ".repeat(15) + "Alice" + " ".repeat(15), lastName: "Zephyr",
  address: "1 Main St.", city: "Madison", telephone: "6085550000",
};
const paddedCases = [
  {
    name: "pet create", table: "pets", create: true, input: paddedPetInput,
    target: { id: 14, ownerId: 1, name: "Nova", birthDate: "2020-01-01", petTypeId: 1 },
    invoke: (context, input) => context.petService.createPet(1, input), project: canonicalPet,
    path: "/owners/1/pets/new", location: "/owners/1",
  },
  {
    name: "pet update", table: "pets", create: false, input: paddedPetInput,
    target: { id: 1, ownerId: 1, name: "Nova", birthDate: "2020-01-01", petTypeId: 1 },
    invoke: (context, input) => context.petService.updatePet(1, 1, input), project: canonicalPet,
    path: "/owners/1/pets/1/edit", location: "/owners/1",
  },
  {
    name: "owner create", table: "owners", create: true, input: paddedOwnerInput,
    target: { id: 11, firstName: "Alice", lastName: "Zephyr", address: "1 Main St.", city: "Madison", telephone: "6085550000" },
    invoke: (context, input) => context.ownerService.createOwner(input), project: canonicalOwner,
    path: "/owners/new", location: "/owners/11",
  },
  {
    name: "owner update", table: "owners", create: false, input: paddedOwnerInput,
    target: { id: 1, firstName: "Alice", lastName: "Zephyr", address: "1 Main St.", city: "Madison", telephone: "6085550000" },
    invoke: (context, input) => context.ownerService.updateOwner(1, input), project: canonicalOwner,
    path: "/owners/1/edit", location: "/owners/1",
  },
];

for (const regression of paddedCases) {
  for (const transport of ["service", "HTTP"]) {
    test(`R-02 native padded ${regression.name} via ${transport}`, async (t) => {
      // Separate database and production seed for each service/HTTP variant.
      const context = createContext(t);
      const before = canonicalState(context.database);
      assert.deepStrictEqual(before, authoritativeSeed);
      const expected = cloneState(before);
      if (regression.create) expected[regression.table].push({ ...regression.target });
      else {
        const index = expected[regression.table].findIndex((row) => row.id === regression.target.id);
        expected[regression.table][index] = { ...regression.target };
      }
      const input = { ...regression.input };
      if (transport === "service") {
        const result = regression.invoke(context, input);
        assert.strictEqual(result.category, "SUCCESS");
        assert.deepStrictEqual(regression.project(result.data), regression.target);
      } else {
        const form = regression.table === "pets"
          ? { name: input.name, birth_date: input.birthDate, type_id: String(input.petTypeId) }
          : { first_name: input.firstName, last_name: input.lastName, address: input.address, city: input.city, telephone: input.telephone };
        const response = await request(context.app).post(regression.path).type("form").send(form);
        assert.strictEqual(response.status, 302);
        assert.strictEqual(response.headers.location, regression.location);
      }
      // Independent whole target plus every other canonical row enforces exactly one row delta.
      assert.deepStrictEqual(canonicalState(context.database), expected);
    });
  }
}
