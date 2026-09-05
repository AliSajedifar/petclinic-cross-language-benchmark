package handlers

import (
	"encoding/json"
	"net/http"

	"petclinic-go/internal/services"
)

type VetHandlers struct {
	Vets *services.VetService
}

func (h *VetHandlers) ShowVetList(w http.ResponseWriter, r *http.Request) {
	result, err := h.Vets.ListVets(requestedPage(r))
	if err != nil {
		internalError(w, r, err)
		return
	}
	if result.Category == services.ValidationError {
		validationResponse(w, r)
		return
	}
	Render(w, r, "vets/list", map[string]any{
		"Title": "Veterinarians", "Vets": result.Items,
		"CurrentPage": result.Page, "TotalPages": result.TotalPages, "TotalItems": result.TotalItems,
	})
}

type specialtyJSON struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type vetJSON struct {
	ID          int64           `json:"id"`
	FirstName   string          `json:"firstName"`
	LastName    string          `json:"lastName"`
	Specialties []specialtyJSON `json:"specialties"`
}

type vetListJSON struct {
	VetList []vetJSON `json:"vetList"`
}

func (h *VetHandlers) ShowResourcesVetList(w http.ResponseWriter, r *http.Request) {
	result, err := h.Vets.ListVets(requestedPage(r))
	if err != nil {
		internalError(w, r, err)
		return
	}
	if result.Category == services.ValidationError {
		validationResponse(w, r)
		return
	}
	vets := make([]vetJSON, 0, len(result.Items))
	for _, vet := range result.Items {
		specialties := make([]specialtyJSON, 0, len(vet.Specialties))
		for _, specialty := range vet.Specialties {
			specialties = append(specialties, specialtyJSON{ID: specialty.ID, Name: specialty.Name})
		}
		vets = append(vets, vetJSON{
			ID: vet.ID, FirstName: vet.FirstName, LastName: vet.LastName, Specialties: specialties,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(vetListJSON{VetList: vets}); err != nil {
		return
	}
}
