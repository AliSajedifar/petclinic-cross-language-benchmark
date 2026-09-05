const test = require("node:test");
const assert = require("node:assert");
const request = require("supertest");
const { freshApp, cleanup } = require("./helpers");

function setup() {
  const { app, db, tmpFile } = freshApp();
  db.prepare("INSERT INTO pet_types (name) VALUES (?)").run("dog");
  db.prepare("INSERT INTO pet_types (name) VALUES (?)").run("cat");
  return { app, db, tmpFile };
}

test("welcome page loads", async () => {
  const { app, db, tmpFile } = setup();
  const res = await request(app).get("/");
  assert.strictEqual(res.status, 200);
  assert.match(res.text, /Welcome to PetClinic/);
  cleanup(tmpFile, db);
});

test("create owner via form", async () => {
  const { app, db, tmpFile } = setup();
  const res = await request(app)
    .post("/owners/new")
    .type("form")
    .send({ first_name: "Jean", last_name: "Coleman", address: "105 N. Lake St.", city: "Monona", telephone: "6085552654" });

  assert.strictEqual(res.status, 302);
  const details = await request(app).get(res.headers.location);
  assert.match(details.text, /Jean Coleman/);
  cleanup(tmpFile, db);
});

test("search is a PREFIX match, not substring", async () => {
  const { app, db, tmpFile } = setup();
  db.prepare(
    "INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)"
  ).run("Betty", "Davis", "638 Cardinal Ave.", "Sun Prairie", "6085551749");

  const substringRes = await request(app).get("/owners?lastName=avis");
  assert.doesNotMatch(substringRes.text, /Betty Davis/);

  const prefixRes = await request(app).get("/owners?lastName=Dav").redirects(1);
  assert.match(prefixRes.text, /Betty Davis/);
  cleanup(tmpFile, db);
});

test("owners list paginates at 5 per page", async () => {
  const { app, db, tmpFile } = setup();
  const insert = db.prepare(
    "INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)"
  );
  for (let i = 0; i < 7; i++) insert.run(`O${i}`, `Z${i}`, "1 Main St.", "Madison", "6085550000");

  const res = await request(app).get("/owners");
  assert.match(res.text, /Page 1 of 2/);
  cleanup(tmpFile, db);
});

test("adding a pet with a duplicate name (case-insensitive) is rejected", async () => {
  const { app, db, tmpFile } = setup();
  const ownerId = db
    .prepare("INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)")
    .run("Jean", "Coleman", "105 N. Lake St.", "Monona", "6085552654").lastInsertRowid;
  const catTypeId = db.prepare("SELECT id FROM pet_types WHERE name = 'cat'").get().id;
  db.prepare("INSERT INTO pets (name, birth_date, type_id, owner_id) VALUES (?, ?, ?, ?)").run(
    "Samantha", "2012-09-04", catTypeId, ownerId
  );

  const res = await request(app)
    .post(`/owners/${ownerId}/pets/new`)
    .type("form")
    .send({ name: "samantha", birth_date: "2020-01-01", type_id: catTypeId });

  assert.strictEqual(res.status, 200); // re-rendered form, not redirected
  assert.match(res.text, /already exists/);
  const count = db.prepare("SELECT COUNT(*) AS c FROM pets WHERE owner_id = ?").get(ownerId).c;
  assert.strictEqual(count, 1);
  cleanup(tmpFile, db);
});

test("a future birth date is rejected", async () => {
  const { app, db, tmpFile } = setup();
  const ownerId = db
    .prepare("INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)")
    .run("George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023").lastInsertRowid;
  const catTypeId = db.prepare("SELECT id FROM pet_types WHERE name = 'cat'").get().id;

  const res = await request(app)
    .post(`/owners/${ownerId}/pets/new`)
    .type("form")
    .send({ name: "FutureCat", birth_date: "2099-01-01", type_id: catTypeId });

  assert.match(res.text, /future/);
  cleanup(tmpFile, db);
});

test("a same-day or past visit date is rejected; a future one is accepted", async () => {
  const { app, db, tmpFile } = setup();
  const ownerId = db
    .prepare("INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)")
    .run("George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023").lastInsertRowid;
  const catTypeId = db.prepare("SELECT id FROM pet_types WHERE name = 'cat'").get().id;
  const petId = db
    .prepare("INSERT INTO pets (name, birth_date, type_id, owner_id) VALUES (?, ?, ?, ?)")
    .run("Leo", "2010-09-07", catTypeId, ownerId).lastInsertRowid;

  const today = "2026-09-04";
  const badRes = await request(app)
    .post(`/owners/${ownerId}/pets/${petId}/visits/new`)
    .type("form")
    .send({ visit_date: today, description: "Same day" });
  assert.match(badRes.text, /after today/);

  const tomorrow = "2026-09-05";
  const goodRes = await request(app)
    .post(`/owners/${ownerId}/pets/${petId}/visits/new`)
    .type("form")
    .send({ visit_date: tomorrow, description: "Future checkup" });
  assert.strictEqual(goodRes.status, 302);
  cleanup(tmpFile, db);
});

test("nonexistent owner returns 404", async () => {
  const { app, db, tmpFile } = setup();
  const res = await request(app).get("/owners/99999");
  assert.strictEqual(res.status, 404);
  cleanup(tmpFile, db);
});

test("trailing slash on /owners/ does NOT match (mirrors Spring 6+'s strict routing default)", async () => {
  const { app, db, tmpFile } = setup();
  const exact = await request(app).get("/owners");
  const trailing = await request(app).get("/owners/");
  assert.strictEqual(exact.status, 200);
  assert.strictEqual(trailing.status, 404);
  cleanup(tmpFile, db);
});

test("owner details page shows the owner's info directly", async () => {
  const { app, db, tmpFile } = setup();
  const ownerId = db
    .prepare("INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)")
    .run("George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023").lastInsertRowid;

  const res = await request(app).get(`/owners/${ownerId}`);
  assert.strictEqual(res.status, 200);
  assert.match(res.text, /George Franklin/);
  assert.match(res.text, /110 W\. Liberty St\./);
  cleanup(tmpFile, db);
});

test("editing an owner updates their info", async () => {
  const { app, db, tmpFile } = setup();
  const ownerId = db
    .prepare("INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)")
    .run("George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023").lastInsertRowid;

  const res = await request(app)
    .post(`/owners/${ownerId}/edit`)
    .type("form")
    .send({ first_name: "George", last_name: "Franklin", address: "999 New St.", city: "Waunakee", telephone: "6085559999" });

  assert.strictEqual(res.status, 302);
  const details = await request(app).get(`/owners/${ownerId}`);
  assert.match(details.text, /999 New St\./);
  assert.match(details.text, /Waunakee/);
  cleanup(tmpFile, db);
});

test("editing an owner with invalid data re-shows the form with errors", async () => {
  const { app, db, tmpFile } = setup();
  const ownerId = db
    .prepare("INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)")
    .run("George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023").lastInsertRowid;

  const res = await request(app)
    .post(`/owners/${ownerId}/edit`)
    .type("form")
    .send({ first_name: "", last_name: "Franklin", address: "110 W. Liberty St.", city: "Madison", telephone: "not-a-phone" });

  assert.strictEqual(res.status, 200); // re-rendered, not redirected
  assert.match(res.text, /class="errors"/);
  const unchanged = db.prepare("SELECT city FROM owners WHERE id = ?").get(ownerId);
  assert.strictEqual(unchanged.city, "Madison"); // original data untouched
  cleanup(tmpFile, db);
});

test("creating an owner with invalid data (blank fields, bad phone) re-shows the form with errors", async () => {
  const { app, db, tmpFile } = setup();
  const res = await request(app)
    .post("/owners/new")
    .type("form")
    .send({ first_name: "", last_name: "", address: "", city: "", telephone: "abc" });

  assert.strictEqual(res.status, 200);
  assert.match(res.text, /class="errors"/);
  const count = db.prepare("SELECT COUNT(*) AS c FROM owners").get().c;
  assert.strictEqual(count, 0); // nothing was saved
  cleanup(tmpFile, db);
});

test("adding a valid new pet succeeds and appears on the owner's page", async () => {
  const { app, db, tmpFile } = setup();
  const ownerId = db
    .prepare("INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)")
    .run("George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023").lastInsertRowid;
  const catTypeId = db.prepare("SELECT id FROM pet_types WHERE name = 'cat'").get().id;

  const res = await request(app)
    .post(`/owners/${ownerId}/pets/new`)
    .type("form")
    .send({ name: "Leo", birth_date: "2010-09-07", type_id: catTypeId });

  assert.strictEqual(res.status, 302);
  const details = await request(app).get(`/owners/${ownerId}`);
  assert.match(details.text, /Leo/);
  assert.match(details.text, /cat/);
  cleanup(tmpFile, db);
});

test("editing a pet updates its info", async () => {
  const { app, db, tmpFile } = setup();
  const ownerId = db
    .prepare("INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)")
    .run("George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023").lastInsertRowid;
  const catTypeId = db.prepare("SELECT id FROM pet_types WHERE name = 'cat'").get().id;
  const dogTypeId = db.prepare("SELECT id FROM pet_types WHERE name = 'dog'").get().id;
  const petId = db
    .prepare("INSERT INTO pets (name, birth_date, type_id, owner_id) VALUES (?, ?, ?, ?)")
    .run("Leo", "2010-09-07", catTypeId, ownerId).lastInsertRowid;

  const res = await request(app)
    .post(`/owners/${ownerId}/pets/${petId}/edit`)
    .type("form")
    .send({ name: "Leonardo", birth_date: "2010-09-07", type_id: dogTypeId });

  assert.strictEqual(res.status, 302);
  const details = await request(app).get(`/owners/${ownerId}`);
  assert.match(details.text, /Leonardo/);
  assert.match(details.text, /dog/);
  cleanup(tmpFile, db);
});

test("editing a pet to a name ANOTHER pet of the same owner already has is rejected (mirrors PetController.processUpdateForm)", async () => {
  const { app, db, tmpFile } = setup();
  const ownerId = db
    .prepare("INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)")
    .run("Jean", "Coleman", "105 N. Lake St.", "Monona", "6085552654").lastInsertRowid;
  const catTypeId = db.prepare("SELECT id FROM pet_types WHERE name = 'cat'").get().id;
  db.prepare("INSERT INTO pets (name, birth_date, type_id, owner_id) VALUES (?, ?, ?, ?)").run(
    "Max", "2012-09-04", catTypeId, ownerId
  );
  const samanthaId = db
    .prepare("INSERT INTO pets (name, birth_date, type_id, owner_id) VALUES (?, ?, ?, ?)")
    .run("Samantha", "2012-09-04", catTypeId, ownerId).lastInsertRowid;

  const res = await request(app)
    .post(`/owners/${ownerId}/pets/${samanthaId}/edit`)
    .type("form")
    .send({ name: "Max", birth_date: "2012-09-04", type_id: catTypeId });

  assert.strictEqual(res.status, 200); // re-rendered, not redirected
  assert.match(res.text, /already exists/);
  const stillSamantha = db.prepare("SELECT name FROM pets WHERE id = ?").get(samanthaId);
  assert.strictEqual(stillSamantha.name, "Samantha"); // unchanged
  cleanup(tmpFile, db);
});

test("editing a pet to keep its OWN existing name is allowed (not a false-positive duplicate)", async () => {
  const { app, db, tmpFile } = setup();
  const ownerId = db
    .prepare("INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)")
    .run("George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023").lastInsertRowid;
  const catTypeId = db.prepare("SELECT id FROM pet_types WHERE name = 'cat'").get().id;
  const petId = db
    .prepare("INSERT INTO pets (name, birth_date, type_id, owner_id) VALUES (?, ?, ?, ?)")
    .run("Leo", "2010-09-07", catTypeId, ownerId).lastInsertRowid;

  const res = await request(app)
    .post(`/owners/${ownerId}/pets/${petId}/edit`)
    .type("form")
    .send({ name: "Leo", birth_date: "2010-09-07", type_id: catTypeId }); // same name, just re-saving

  assert.strictEqual(res.status, 302); // should succeed, not be rejected as a duplicate of itself
  cleanup(tmpFile, db);
});

test("visits are listed oldest-first (mirrors Pet's @OrderBy(\"date ASC\"))", async () => {
  const { app, db, tmpFile } = setup();
  const ownerId = db
    .prepare("INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)")
    .run("Jean", "Coleman", "105 N. Lake St.", "Monona", "6085552654").lastInsertRowid;
  const catTypeId = db.prepare("SELECT id FROM pet_types WHERE name = 'cat'").get().id;
  const petId = db
    .prepare("INSERT INTO pets (name, birth_date, type_id, owner_id) VALUES (?, ?, ?, ?)")
    .run("Samantha", "2012-09-04", catTypeId, ownerId).lastInsertRowid;
  // insert out of order on purpose
  db.prepare("INSERT INTO visits (visit_date, description, pet_id) VALUES (?, ?, ?)").run("2013-01-04", "spayed", petId);
  db.prepare("INSERT INTO visits (visit_date, description, pet_id) VALUES (?, ?, ?)").run("2013-01-01", "rabies shot", petId);

  const res = await request(app).get(`/owners/${ownerId}`);
  const rabiesIndex = res.text.indexOf("rabies shot");
  const spayedIndex = res.text.indexOf("spayed");
  assert.ok(rabiesIndex > -1 && spayedIndex > -1);
  assert.ok(rabiesIndex < spayedIndex, "the earlier visit (rabies shot, 01-01) should be listed before the later one (spayed, 01-04)");
  cleanup(tmpFile, db);
});

test("an unknown path (not just a missing owner) returns 404", async () => {
  const { app, db, tmpFile } = setup();
  const res = await request(app).get("/this/path/does/not/exist");
  assert.strictEqual(res.status, 404);
  cleanup(tmpFile, db);
});

test("Owner model methods: addPet/getPet mirror Java's Owner.addPet/getPet", async () => {
  const { tmpFile, db } = freshApp();
  // require these AFTER freshApp() clears the module cache, so we get the
  // fresh Owner/Pet classes bound to THIS test's db file, not a stale
  // reference bound to a previous test's already-deleted temp db
  const Owner = require("../src/models/Owner");
  const Pet = require("../src/models/Pet");

  const owner = new Owner();
  Object.assign(owner, { firstName: "Eduardo", lastName: "Rodriquez", address: "x", city: "y", telephone: "6085550000" });
  owner.save();

  const rosy = new Pet({ id: undefined, name: "Rosy", birth_date: "2011-04-17", type_id: 1, owner_id: undefined });
  owner.addPet(rosy);

  assert.strictEqual(owner.getPet("rosy"), rosy); // case-insensitive lookup, in-memory pet
  assert.strictEqual(owner.getPet("Nonexistent"), null);
  cleanup(tmpFile, db);
});
