const path = require("path");
const express = require("express");
const session = require("express-session");

const db = require("./db");
const { flashMiddleware } = require("./middleware/flash");
const mainRoutes = require("./routes/main");
const {
  configureStrictOwnerRouting,
  createOwnerHandlers,
  createOwnerRouter,
  registerOwnerCollectionRoute,
} = require("./routes/owners");
const { createVetRouter } = require("./routes/vets");
const SqliteStore = require("./persistence/SqliteStore");
const OwnerService = require("./services/OwnerService");
const PetService = require("./services/PetService");
const VisitService = require("./services/VisitService");
const VetService = require("./services/VetService");
const { fixedClock } = require("./validators");

function createApp() {
  const app = express();
  const store = new SqliteStore(db);
  const dependencies = {
    store,
    ownerService: new OwnerService(store, fixedClock),
    petService: new PetService(store, fixedClock),
    visitService: new VisitService(store, fixedClock),
    vetService: new VetService(store, fixedClock),
  };
  const ownerHandlers = createOwnerHandlers(dependencies);

  configureStrictOwnerRouting(app);
  app.set("view engine", "ejs");
  app.set("views", path.join(__dirname, "views"));
  app.use(express.urlencoded({ extended: false }));
  app.use(express.static(path.join(__dirname, "public")));
  app.use(
    session({
      secret: process.env.SECRET_KEY || "petclinic-dev-secret-key",
      resave: false,
      saveUninitialized: true,
    })
  );
  app.use(flashMiddleware);
  app.use("/", mainRoutes);
  registerOwnerCollectionRoute(app, ownerHandlers.listOwners);
  app.use("/owners", createOwnerRouter(dependencies, ownerHandlers));
  app.use("/", createVetRouter(dependencies));
  app.use(function notFound(req, res) {
    return res.status(404).render("error", { message: "The resource was not found." });
  });
  app.use(function serverError(err, req, res, next) {
    console.error(err);
    return res.status(500).render("error", { message: "Something went wrong." });
  });
  return app;
}

module.exports = createApp;
