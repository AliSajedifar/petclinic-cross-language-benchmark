const { SUCCESS } = require("../services/ServiceResult");

function pageNumber(value) {
  if (value === undefined || value === "") return 1;
  return Number(value);
}

function createVetHandlers(dependencies) {
  const { vetService } = dependencies;

  function listVetsHtml(req, res) {
    const result = vetService.listVets(pageNumber(req.query.page));
    if (result.category !== SUCCESS) {
      return res.status(400).render("error", { message: "Invalid vets page." });
    }
    return res.render("vets/list", {
      vets: result.data.items,
      currentPage: result.data.page,
      totalPages: Math.max(1, result.data.totalPages),
      totalItems: result.data.totalItems,
    });
  }

  function listVetsJson(req, res) {
    const result = vetService.listVets(pageNumber(req.query.page));
    if (result.category !== SUCCESS) {
      return res.status(400).json({ error: "VALIDATION_ERROR" });
    }
    return res.json({
      vetList: result.data.items.map((vet) => ({
        id: vet.id,
        firstName: vet.firstName,
        lastName: vet.lastName,
        specialties: vet.specialties.map((specialty) => ({
          id: specialty.id,
          name: specialty.name,
        })),
      })),
    });
  }

  return { listVetsHtml, listVetsJson };
}

function createVetRouter(dependencies) {
  const express = require("express");
  const router = express.Router();
  const handlers = createVetHandlers(dependencies);
  router.get("/vets.html", handlers.listVetsHtml);
  router.get("/vets", handlers.listVetsJson);
  return router;
}

module.exports = { createVetHandlers, createVetRouter };
