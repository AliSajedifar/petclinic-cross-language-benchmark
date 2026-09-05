const { NOT_FOUND, SUCCESS } = require("../services/ServiceResult");
const { loadOwnerPet } = require("../http/viewData");

const OWNERS_COLLECTION_PATH = "/owners";

function matchesOwnersCollectionPath(path) {
  return path === OWNERS_COLLECTION_PATH;
}

function configureStrictOwnerRouting(app) {
  app.set("strict routing", true);
}

function registerOwnerCollectionRoute(app, handler) {
  app.get(OWNERS_COLLECTION_PATH, handler);
}

function numericId(value) {
  return Number(value);
}

function pageNumber(value) {
  if (value === undefined || value === "") return 1;
  return Number(value);
}

function ownerInput(body) {
  return {
    firstName: body.first_name,
    lastName: body.last_name,
    address: body.address,
    city: body.city,
    telephone: body.telephone,
  };
}

function petInput(body) {
  return {
    name: body.name,
    birthDate: body.birth_date,
    petTypeId: Number(body.type_id),
  };
}

function visitInput(body) {
  return { date: body.visit_date, description: body.description };
}

function flash(req, category, message) {
  if (typeof req.flash === "function") req.flash(category, message);
}

function renderNotFound(res) {
  return res.status(404).render("error", { message: "The resource was not found." });
}

function formErrors(result) {
  const names = {
    firstName: "first_name",
    lastName: "last_name",
    birthDate: "birth_date",
    petTypeId: "type_id",
    date: "visit_date",
  };
  const messages = {
    telephone: "Telephone must contain exactly 10 ASCII digits",
    birthDate: "Birth date cannot be in the future",
    petTypeId: "Pet type must exist",
    date: "Visit date must be after today",
    name: result.category === "CONFLICT" ? "already exists" : "This field is required",
  };
  const field = names[result.field] || result.field;
  return { [field]: [messages[result.field] || "This field is required"] };
}

function createOwnerHandlers(dependencies) {
  const { ownerService, petService, visitService, store } = dependencies;

  function findOwners(req, res) {
    return res.render("owners/find");
  }

  function listOwners(req, res) {
    const prefix = typeof req.query.lastName === "string" ? req.query.lastName : "";
    const result = ownerService.searchOwners(prefix, pageNumber(req.query.page));
    if (result.category !== SUCCESS) {
      return res.status(400).render("error", { message: "Invalid owners search." });
    }
    const page = result.data;
    if (prefix && page.totalItems === 0) {
      flash(req, "error", "not found");
      return res.render("owners/find");
    }
    if (prefix && page.totalItems === 1) return res.redirect(`/owners/${page.items[0].id}`);
    return res.render("owners/list", {
      owners: page.items,
      currentPage: page.page,
      totalPages: Math.max(1, page.totalPages),
      totalItems: page.totalItems,
    });
  }

  function showNewOwner(req, res) {
    return res.render("owners/form", {
      title: "New Owner",
      values: {},
      errors: {},
      owner: null,
    });
  }

  function createOwner(req, res) {
    const result = ownerService.createOwner(ownerInput(req.body));
    if (result.category !== SUCCESS) {
      flash(req, "error", "There was an error in creating the owner.");
      return res.render("owners/form", {
        title: "New Owner",
        values: req.body,
        errors: formErrors(result),
        owner: null,
      });
    }
    flash(req, "success", "New Owner Created");
    return res.redirect(`/owners/${result.data.id}`);
  }

  function showEditOwner(req, res) {
    const result = ownerService.getOwner(numericId(req.params.ownerId));
    if (result.category !== SUCCESS) return renderNotFound(res);
    const owner = result.data;
    return res.render("owners/form", {
      title: "Edit Owner",
      values: {
        first_name: owner.firstName,
        last_name: owner.lastName,
        address: owner.address,
        city: owner.city,
        telephone: owner.telephone,
      },
      errors: {},
      owner,
    });
  }

  function updateOwner(req, res) {
    const result = ownerService.updateOwner(numericId(req.params.ownerId), ownerInput(req.body));
    if (result.category === NOT_FOUND) return renderNotFound(res);
    if (result.category !== SUCCESS) {
      flash(req, "error", "There was an error in updating the owner.");
      return res.render("owners/form", {
        title: "Edit Owner",
        values: req.body,
        errors: formErrors(result),
        owner: { id: numericId(req.params.ownerId) },
      });
    }
    flash(req, "success", "Owner Values Updated");
    return res.redirect(`/owners/${result.data.id}`);
  }

  function ownerDetails(req, res) {
    const result = ownerService.getOwner(numericId(req.params.ownerId));
    if (result.category !== SUCCESS) return renderNotFound(res);
    return res.render("owners/details", { owner: result.data });
  }

  function showNewPet(req, res) {
    const result = ownerService.getOwner(numericId(req.params.ownerId));
    if (result.category !== SUCCESS) return renderNotFound(res);
    return res.render("pets/form", {
      title: "New Pet",
      owner: result.data,
      pet: null,
      petTypes: store.listPetTypes(),
      values: {},
      errors: {},
    });
  }

  function createPet(req, res) {
    const ownerId = numericId(req.params.ownerId);
    const result = petService.createPet(ownerId, petInput(req.body));
    if (result.category === NOT_FOUND) return renderNotFound(res);
    const ownerResult = ownerService.getOwner(ownerId);
    if (result.category !== SUCCESS) {
      return res.render("pets/form", {
        title: "New Pet",
        owner: ownerResult.data,
        pet: null,
        petTypes: store.listPetTypes(),
        values: req.body,
        errors: formErrors(result),
      });
    }
    flash(req, "success", "New Pet has been Added");
    return res.redirect(`/owners/${ownerId}`);
  }

  function showEditPet(req, res) {
    const result = loadOwnerPet(
      ownerService,
      store,
      numericId(req.params.ownerId),
      numericId(req.params.petId)
    );
    if (result.category !== SUCCESS) return renderNotFound(res);
    const { owner, pet } = result.data;
    return res.render("pets/form", {
      title: "Edit Pet",
      owner,
      pet,
      petTypes: store.listPetTypes(),
      values: { name: pet.name, birth_date: pet.birthDate, type_id: pet.typeId },
      errors: {},
    });
  }

  function updatePet(req, res) {
    const ownerId = numericId(req.params.ownerId);
    const petId = numericId(req.params.petId);
    const result = petService.updatePet(ownerId, petId, petInput(req.body));
    if (result.category === NOT_FOUND) return renderNotFound(res);
    const view = loadOwnerPet(ownerService, store, ownerId, petId);
    if (result.category !== SUCCESS) {
      return res.render("pets/form", {
        title: "Edit Pet",
        owner: view.data.owner,
        pet: view.data.pet,
        petTypes: store.listPetTypes(),
        values: req.body,
        errors: formErrors(result),
      });
    }
    flash(req, "success", "Pet details has been edited");
    return res.redirect(`/owners/${ownerId}`);
  }

  function showNewVisit(req, res) {
    const result = loadOwnerPet(
      ownerService,
      store,
      numericId(req.params.ownerId),
      numericId(req.params.petId)
    );
    if (result.category !== SUCCESS) return renderNotFound(res);
    return res.render("visits/form", {
      owner: result.data.owner,
      pet: result.data.pet,
      values: {},
      errors: {},
    });
  }

  function createVisit(req, res) {
    const ownerId = numericId(req.params.ownerId);
    const petId = numericId(req.params.petId);
    const result = visitService.createVisit(ownerId, petId, visitInput(req.body));
    if (result.category === NOT_FOUND) return renderNotFound(res);
    const view = loadOwnerPet(ownerService, store, ownerId, petId);
    if (result.category !== SUCCESS) {
      return res.render("visits/form", {
        owner: view.data.owner,
        pet: view.data.pet,
        values: req.body,
        errors: formErrors(result),
      });
    }
    flash(req, "success", "Your visit has been booked");
    return res.redirect(`/owners/${ownerId}`);
  }

  return {
    createOwner,
    createPet,
    createVisit,
    findOwners,
    listOwners,
    ownerDetails,
    showEditOwner,
    showEditPet,
    showNewOwner,
    showNewPet,
    showNewVisit,
    updateOwner,
    updatePet,
  };
}

function createOwnerRouter(dependencies, existingHandlers) {
  const express = require("express");
  const router = express.Router();
  const handlers = existingHandlers || createOwnerHandlers(dependencies);
  router.get("/find", handlers.findOwners);
  router.get("/new", handlers.showNewOwner);
  router.post("/new", handlers.createOwner);
  router.get("/:ownerId/edit", handlers.showEditOwner);
  router.post("/:ownerId/edit", handlers.updateOwner);
  router.get("/:ownerId/pets/new", handlers.showNewPet);
  router.post("/:ownerId/pets/new", handlers.createPet);
  router.get("/:ownerId/pets/:petId/edit", handlers.showEditPet);
  router.post("/:ownerId/pets/:petId/edit", handlers.updatePet);
  router.get("/:ownerId/pets/:petId/visits/new", handlers.showNewVisit);
  router.post("/:ownerId/pets/:petId/visits/new", handlers.createVisit);
  router.get("/:ownerId", handlers.ownerDetails);
  return router;
}

module.exports = {
  OWNERS_COLLECTION_PATH,
  configureStrictOwnerRouting,
  createOwnerHandlers,
  createOwnerRouter,
  matchesOwnersCollectionPath,
  registerOwnerCollectionRoute,
};
