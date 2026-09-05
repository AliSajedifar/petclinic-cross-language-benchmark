const test = require("node:test");
const assert = require("node:assert");
const request = require("supertest");
const { freshApp, cleanup } = require("./helpers");

test("vets.html shows the HTML list", async () => {
  const { app, db, tmpFile } = freshApp();
  const vetId = db.prepare("INSERT INTO vets (first_name, last_name) VALUES (?, ?)").run("Helen", "Leary").lastInsertRowid;
  const specId = db.prepare("INSERT INTO specialties (name) VALUES (?)").run("radiology").lastInsertRowid;
  db.prepare("INSERT INTO vet_specialties (vet_id, specialty_id) VALUES (?, ?)").run(vetId, specId);

  const res = await request(app).get("/vets.html");
  assert.strictEqual(res.status, 200);
  assert.match(res.text, /Helen Leary/);
  assert.match(res.text, /radiology/);
  cleanup(tmpFile, db);
});

test("GET /vets returns JSON with the vetList wrapper shape", async () => {
  const { app, db, tmpFile } = freshApp();
  db.prepare("INSERT INTO vets (first_name, last_name) VALUES (?, ?)").run("James", "Carter");

  const res = await request(app).get("/vets");
  assert.strictEqual(res.status, 200);
  assert.ok(res.body.vetList.some((v) => v.lastName === "Carter"));
  cleanup(tmpFile, db);
});

test("vets.html paginates at 5 per page", async () => {
  const { app, db, tmpFile } = freshApp();
  const insert = db.prepare("INSERT INTO vets (first_name, last_name) VALUES (?, ?)");
  for (let i = 0; i < 7; i++) insert.run(`Vet${i}`, `Last${i}`);

  const res = await request(app).get("/vets.html");
  assert.match(res.text, /Page 1 of 2/);
  const res2 = await request(app).get("/vets.html?page=2");
  assert.match(res2.text, /Page 2 of 2/);
  cleanup(tmpFile, db);
});

test("GET /vets JSON reports exact specialty objects without additional properties", async () => {
  const { app, db, tmpFile } = freshApp();
  const vetId = db.prepare("INSERT INTO vets (first_name, last_name) VALUES (?, ?)").run("Linda", "Douglas").lastInsertRowid;
  const surgeryId = db.prepare("INSERT INTO specialties (name) VALUES (?)").run("surgery").lastInsertRowid;
  const dentistryId = db.prepare("INSERT INTO specialties (name) VALUES (?)").run("dentistry").lastInsertRowid;
  db.prepare("INSERT INTO vet_specialties (vet_id, specialty_id) VALUES (?, ?)").run(vetId, surgeryId);
  db.prepare("INSERT INTO vet_specialties (vet_id, specialty_id) VALUES (?, ?)").run(vetId, dentistryId);

  const res = await request(app).get("/vets");
  const linda = res.body.vetList.find((v) => v.lastName === "Douglas");
  assert.deepStrictEqual(linda.specialties, [
    { id: dentistryId, name: "dentistry" },
    { id: surgeryId, name: "surgery" },
  ]);
  assert.deepStrictEqual(Object.keys(linda).sort(), ["firstName", "id", "lastName", "specialties"]);
  cleanup(tmpFile, db);
});

test("/vets JSON uses one-based pages of five", async () => {
  const { app, db, tmpFile } = freshApp();
  const insert = db.prepare("INSERT INTO vets (first_name, last_name) VALUES (?, ?)");
  for (let i = 0; i < 7; i++) insert.run(`Vet${i}`, `Last${i}`);

  const res = await request(app).get("/vets");
  const res2 = await request(app).get("/vets?page=2");
  assert.strictEqual(res.body.vetList.length, 5);
  assert.strictEqual(res2.body.vetList.length, 2);
  cleanup(tmpFile, db);
});
