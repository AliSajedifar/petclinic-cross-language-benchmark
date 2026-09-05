package services

import (
	"database/sql"
	"sort"

	"petclinic-go/internal/db"
	"petclinic-go/internal/models"
)

type VetService struct {
	database *sql.DB
	clock    Clock
}

func NewVetService(database *sql.DB, clock Clock) *VetService {
	return &VetService{database: database, clock: clock}
}

func (s *VetService) ListVets(page int) (VetPageResult, error) {
	result := VetPageResult{Category: Success, Page: page, PageSize: PageSize}
	if page < 1 {
		result.Category = ValidationError
		result.Field = "page"
		return result, nil
	}
	var vets []*models.Vet
	vets, total, err := db.FindAllVets(s.database, page, PageSize)
	if err != nil {
		return VetPageResult{}, err
	}
	for _, vet := range vets {
		vet.Specialties = orderedSpecialties(vet.Specialties)
	}
	result.Items = vets
	result.TotalItems = total
	result.TotalPages = totalPages(total)
	return result, nil
}

func orderedSpecialties(specialties []*models.Specialty) []*models.Specialty {
	ordered := append([]*models.Specialty(nil), specialties...)
	sort.SliceStable(ordered, func(left, right int) bool {
		if ordered[left].Name != ordered[right].Name {
			return ordered[left].Name < ordered[right].Name
		}
		return ordered[left].ID < ordered[right].ID
	})
	return ordered
}
