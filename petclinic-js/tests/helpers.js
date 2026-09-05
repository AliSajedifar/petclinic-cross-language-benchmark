const fs = require("fs");
const path = require("path");
const os = require("os");

function freshApp() {
  // isolate each test run with its own temp sqlite file so tests don't clobber
  // the real data/petclinic.db or each other
  const tmpFile = path.join(os.tmpdir(), `petclinic-test-${Date.now()}-${Math.random()}.db`);
  process.env.DATABASE_PATH = tmpFile;
  delete require.cache[require.resolve("../src/db")];
  delete require.cache[require.resolve("../src/models/Owner")];
  delete require.cache[require.resolve("../src/models/Pet")];
  delete require.cache[require.resolve("../src/models/PetType")];
  delete require.cache[require.resolve("../src/models/Specialty")];
  delete require.cache[require.resolve("../src/models/Vet")];
  delete require.cache[require.resolve("../src/models/Visit")];
  delete require.cache[require.resolve("../src/routes/owners")];
  delete require.cache[require.resolve("../src/routes/vets")];
  delete require.cache[require.resolve("../src/routes/main")];
  delete require.cache[require.resolve("../src/app")];

  const createApp = require("../src/app");
  const db = require("../src/db");
  return { app: createApp(), db, tmpFile };
}

function cleanup(tmpFile, db) {
  if (db) {
    try {
      db.close();
    } catch (e) {
      /* already closed */
    }
  }
  try {
    fs.unlinkSync(tmpFile);
  } catch (e) {
    /* ignore */
  }
}

module.exports = { freshApp, cleanup };
