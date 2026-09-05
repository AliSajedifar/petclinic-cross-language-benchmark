package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"petclinic-go/internal/db"
	"petclinic-go/internal/models"
	"petclinic-go/internal/services"
)

const PageSize = services.PageSize

type OwnerHandlers struct {
	DB      *sql.DB
	Owners  *services.OwnerService
	Pets    *services.PetService
	Visits  *services.VisitService
}

func pathInt64(r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	return id, err == nil && id > 0
}

func requestedPage(r *http.Request) int {
	raw := r.URL.Query().Get("page")
	if raw == "" {
		return 1
	}
	page, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return page
}

func notFound(w http.ResponseWriter, r *http.Request) {
	RenderStatus(w, r, http.StatusNotFound, "error", map[string]any{
		"Title": "Not Found", "Message": "Resource not found.",
	})
}

func internalError(w http.ResponseWriter, r *http.Request, err error) {
	RenderStatus(w, r, http.StatusInternalServerError, "error", map[string]any{
		"Title": "Error", "Message": err.Error(),
	})
}

func validationResponse(w http.ResponseWriter, r *http.Request) {
	RenderStatus(w, r, http.StatusBadRequest, "error", map[string]any{
		"Title": "Bad Request", "Message": "The request is invalid.",
	})
}

func formValue(r *http.Request, canonical, legacy string) string {
	if values, ok := r.Form[canonical]; ok && len(values) > 0 {
		return values[0]
	}
	return r.FormValue(legacy)
}

func ownerInput(r *http.Request) services.OwnerInput {
	return services.OwnerInput{
		FirstName: formValue(r, "firstName", "first_name"),
		LastName:  formValue(r, "lastName", "last_name"),
		Address:   r.FormValue("address"),
		City:      r.FormValue("city"),
		Telephone: r.FormValue("telephone"),
	}
}

func petInput(r *http.Request) services.PetInput {
	typeID, _ := strconv.ParseInt(formValue(r, "petTypeId", "type_id"), 10, 64)
	return services.PetInput{
		Name:      r.FormValue("name"),
		BirthDate: formValue(r, "birthDate", "birth_date"),
		PetTypeID: typeID,
	}
}

func visitInput(r *http.Request) services.VisitInput {
	return services.VisitInput{
		Date:        formValue(r, "date", "visit_date"),
		Description: r.FormValue("description"),
	}
}

func templateField(field string) string {
	switch field {
	case "firstName":
		return "first_name"
	case "lastName":
		return "last_name"
	case "birthDate":
		return "birth_date"
	case "petTypeId":
		return "type_id"
	case "date":
		return "visit_date"
	default:
		return field
	}
}

func resultErrors(category services.Category, field string) FieldErrors {
	message := "This field is invalid"
	if category == services.Conflict {
		message = "already exists"
	} else if field == "birthDate" {
		message = "Birth date cannot be in the future and must be a valid date"
	} else if field == "date" {
		message = "Visit date must be after today and must be a valid date"
	} else if field == "telephone" {
		message = "Telephone must be exactly 10 ASCII digits"
	}
	return FieldErrors{templateField(field): []string{message}}
}

func ownerValues(input services.OwnerInput) map[string]string {
	return map[string]string{
		"first_name": input.FirstName,
		"last_name":  input.LastName,
		"address":    input.Address,
		"city":       input.City,
		"telephone":  input.Telephone,
	}
}

func petValues(input services.PetInput) map[string]string {
	return map[string]string{
		"name": input.Name, "birth_date": input.BirthDate,
		"type_id": strconv.FormatInt(input.PetTypeID, 10),
	}
}

func visitValues(input services.VisitInput) map[string]string {
	return map[string]string{"visit_date": input.Date, "description": input.Description}
}

func (h *OwnerHandlers) loadOwner(w http.ResponseWriter, r *http.Request, ownerID int64) (*models.Owner, bool) {
	result, err := h.Owners.GetOwner(ownerID)
	if err != nil {
		internalError(w, r, err)
		return nil, false
	}
	if result.Category != services.Success {
		notFound(w, r)
		return nil, false
	}
	return result.Owner, true
}

func (h *OwnerHandlers) loadOwnerPet(w http.ResponseWriter, r *http.Request, ownerID, petID int64) (*models.Owner, *models.Pet, bool) {
	view, category, err := services.LoadOwnerPet(h.Owners, ownerID, petID)
	if err != nil {
		internalError(w, r, err)
		return nil, nil, false
	}
	if category != services.Success {
		notFound(w, r)
		return nil, nil, false
	}
	return view.Owner, view.Pet, true
}

func (h *OwnerHandlers) Find(w http.ResponseWriter, r *http.Request) {
	Render(w, r, "owners/find", map[string]any{"Title": "Find Owners"})
}

func (h *OwnerHandlers) List(w http.ResponseWriter, r *http.Request) {
	prefix := r.URL.Query().Get("lastName")
	result, err := h.Owners.SearchOwners(prefix, requestedPage(r))
	if err != nil {
		internalError(w, r, err)
		return
	}
	if result.Category == services.ValidationError {
		validationResponse(w, r)
		return
	}
	if prefix != "" && result.TotalItems == 0 {
		SetFlash(w, "error", "not found")
		Render(w, r, "owners/find", map[string]any{"Title": "Find Owners"})
		return
	}
	if prefix != "" && result.TotalItems == 1 {
		http.Redirect(w, r, "/owners/"+strconv.FormatInt(result.Items[0].ID, 10), http.StatusFound)
		return
	}
	Render(w, r, "owners/list", map[string]any{
		"Title": "Owners", "Owners": result.Items,
		"CurrentPage": result.Page, "TotalPages": result.TotalPages, "TotalItems": result.TotalItems,
	})
}

func (h *OwnerHandlers) NewForm(w http.ResponseWriter, r *http.Request) {
	Render(w, r, "owners/form", map[string]any{
		"Title": "New Owner", "Values": map[string]string{}, "Errors": FieldErrors{},
	})
}

func (h *OwnerHandlers) Create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		validationResponse(w, r)
		return
	}
	input := ownerInput(r)
	result, err := h.Owners.CreateOwner(input)
	if err != nil {
		internalError(w, r, err)
		return
	}
	if result.Category == services.Success {
		SetFlash(w, "success", "New Owner Created")
		http.Redirect(w, r, "/owners/"+strconv.FormatInt(result.Owner.ID, 10), http.StatusFound)
		return
	}
	Render(w, r, "owners/form", map[string]any{
		"Title": "New Owner", "Values": ownerValues(input), "Errors": resultErrors(result.Category, result.Field),
	})
}

func (h *OwnerHandlers) EditForm(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := pathInt64(r, "ownerId")
	if !ok {
		notFound(w, r)
		return
	}
	owner, ok := h.loadOwner(w, r, ownerID)
	if !ok {
		return
	}
	Render(w, r, "owners/form", map[string]any{
		"Title": "Edit Owner", "Owner": owner,
		"Values": ownerValues(services.OwnerInput{
			FirstName: owner.FirstName, LastName: owner.LastName, Address: owner.Address,
			City: owner.City, Telephone: owner.Telephone,
		}),
		"Errors": FieldErrors{},
	})
}

func (h *OwnerHandlers) Update(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := pathInt64(r, "ownerId")
	if !ok {
		notFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		validationResponse(w, r)
		return
	}
	input := ownerInput(r)
	result, err := h.Owners.UpdateOwner(ownerID, input)
	if err != nil {
		internalError(w, r, err)
		return
	}
	if result.Category == services.NotFound {
		notFound(w, r)
		return
	}
	if result.Category == services.Success {
		SetFlash(w, "success", "Owner Values Updated")
		http.Redirect(w, r, "/owners/"+strconv.FormatInt(result.Owner.ID, 10), http.StatusFound)
		return
	}
	owner, ok := h.loadOwner(w, r, ownerID)
	if !ok {
		return
	}
	Render(w, r, "owners/form", map[string]any{
		"Title": "Edit Owner", "Owner": owner, "Values": ownerValues(input),
		"Errors": resultErrors(result.Category, result.Field),
	})
}

func (h *OwnerHandlers) Details(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := pathInt64(r, "ownerId")
	if !ok {
		notFound(w, r)
		return
	}
	owner, ok := h.loadOwner(w, r, ownerID)
	if !ok {
		return
	}
	Render(w, r, "owners/details", map[string]any{"Title": "Owner " + owner.FullName(), "Owner": owner})
}

func (h *OwnerHandlers) renderPetForm(w http.ResponseWriter, r *http.Request, title string, owner *models.Owner, pet *models.Pet, values map[string]string, errs FieldErrors) {
	petTypes, err := db.FindAllPetTypes(h.DB)
	if err != nil {
		internalError(w, r, err)
		return
	}
	Render(w, r, "pets/form", map[string]any{
		"Title": title, "Owner": owner, "Pet": pet, "PetTypes": petTypes, "Values": values, "Errors": errs,
	})
}

func (h *OwnerHandlers) NewPetForm(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := pathInt64(r, "ownerId")
	if !ok {
		notFound(w, r)
		return
	}
	owner, ok := h.loadOwner(w, r, ownerID)
	if ok {
		h.renderPetForm(w, r, "New Pet", owner, nil, map[string]string{}, FieldErrors{})
	}
}

func (h *OwnerHandlers) CreatePet(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := pathInt64(r, "ownerId")
	if !ok {
		notFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		validationResponse(w, r)
		return
	}
	input := petInput(r)
	result, err := h.Pets.CreatePet(ownerID, input)
	if err != nil {
		internalError(w, r, err)
		return
	}
	if result.Category == services.NotFound {
		notFound(w, r)
		return
	}
	if result.Category == services.Success {
		SetFlash(w, "success", "New Pet has been Added")
		http.Redirect(w, r, "/owners/"+strconv.FormatInt(ownerID, 10), http.StatusFound)
		return
	}
	owner, ok := h.loadOwner(w, r, ownerID)
	if ok {
		h.renderPetForm(w, r, "New Pet", owner, nil, petValues(input), resultErrors(result.Category, result.Field))
	}
}

func (h *OwnerHandlers) EditPetForm(w http.ResponseWriter, r *http.Request) {
	ownerID, ownerOK := pathInt64(r, "ownerId")
	petID, petOK := pathInt64(r, "petId")
	if !ownerOK || !petOK {
		notFound(w, r)
		return
	}
	owner, pet, ok := h.loadOwnerPet(w, r, ownerID, petID)
	if ok {
		h.renderPetForm(w, r, "Edit Pet", owner, pet, map[string]string{
			"name": pet.Name, "birth_date": pet.BirthDate, "type_id": strconv.FormatInt(pet.TypeID, 10),
		}, FieldErrors{})
	}
}

func (h *OwnerHandlers) UpdatePet(w http.ResponseWriter, r *http.Request) {
	ownerID, ownerOK := pathInt64(r, "ownerId")
	petID, petOK := pathInt64(r, "petId")
	if !ownerOK || !petOK {
		notFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		validationResponse(w, r)
		return
	}
	input := petInput(r)
	result, err := h.Pets.UpdatePet(ownerID, petID, input)
	if err != nil {
		internalError(w, r, err)
		return
	}
	if result.Category == services.NotFound {
		notFound(w, r)
		return
	}
	if result.Category == services.Success {
		SetFlash(w, "success", "Pet details has been edited")
		http.Redirect(w, r, "/owners/"+strconv.FormatInt(ownerID, 10), http.StatusFound)
		return
	}
	owner, pet, ok := h.loadOwnerPet(w, r, ownerID, petID)
	if ok {
		h.renderPetForm(w, r, "Edit Pet", owner, pet, petValues(input), resultErrors(result.Category, result.Field))
	}
}

func (h *OwnerHandlers) NewVisitForm(w http.ResponseWriter, r *http.Request) {
	ownerID, ownerOK := pathInt64(r, "ownerId")
	petID, petOK := pathInt64(r, "petId")
	if !ownerOK || !petOK {
		notFound(w, r)
		return
	}
	owner, pet, ok := h.loadOwnerPet(w, r, ownerID, petID)
	if ok {
		Render(w, r, "visits/form", map[string]any{
			"Title": "New Visit", "Owner": owner, "Pet": pet,
			"Values": map[string]string{}, "Errors": FieldErrors{},
		})
	}
}

func (h *OwnerHandlers) CreateVisit(w http.ResponseWriter, r *http.Request) {
	ownerID, ownerOK := pathInt64(r, "ownerId")
	petID, petOK := pathInt64(r, "petId")
	if !ownerOK || !petOK {
		notFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		validationResponse(w, r)
		return
	}
	input := visitInput(r)
	result, err := h.Visits.CreateVisit(ownerID, petID, input)
	if err != nil {
		internalError(w, r, err)
		return
	}
	if result.Category == services.NotFound {
		notFound(w, r)
		return
	}
	if result.Category == services.Success {
		SetFlash(w, "success", "Your visit has been booked")
		http.Redirect(w, r, "/owners/"+strconv.FormatInt(ownerID, 10), http.StatusFound)
		return
	}
	owner, pet, ok := h.loadOwnerPet(w, r, ownerID, petID)
	if ok {
		Render(w, r, "visits/form", map[string]any{
			"Title": "New Visit", "Owner": owner, "Pet": pet,
			"Values": visitValues(input), "Errors": resultErrors(result.Category, result.Field),
		})
	}
}
