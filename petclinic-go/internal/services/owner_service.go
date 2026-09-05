package services

import (
	"database/sql"

	"petclinic-go/internal/db"
	"petclinic-go/internal/models"
)

type OwnerService struct {
	database *sql.DB
	clock    Clock
}

func NewOwnerService(database *sql.DB, clock Clock) *OwnerService {
	return &OwnerService{database: database, clock: clock}
}

func (s *OwnerService) SearchOwners(prefix string, page int) (OwnerPageResult, error) {
	result := OwnerPageResult{Category: Success, Page: page, PageSize: PageSize}
	if page < 1 {
		result.Category = ValidationError
		result.Field = "page"
		return result, nil
	}
	owners, total, err := db.FindByLastNameStartingWith(s.database, prefix, page, PageSize)
	if err != nil {
		return OwnerPageResult{}, err
	}
	result.Items = owners
	result.TotalItems = total
	result.TotalPages = totalPages(total)
	return result, nil
}

func (s *OwnerService) GetOwner(ownerID int64) (OwnerResult, error) {
	owner, err := db.FindOwnerByID(s.database, ownerID)
	if err != nil {
		return OwnerResult{}, err
	}
	if owner == nil {
		return OwnerResult{Category: NotFound}, nil
	}
	return OwnerResult{Category: Success, Owner: owner}, nil
}

func (s *OwnerService) CreateOwner(input OwnerInput) (OwnerResult, error) {
	normalized, field := normalizeOwnerInput(input)
	if field != "" {
		return OwnerResult{Category: ValidationError, Field: field}, nil
	}
	owner := &models.Owner{
		Person: models.Person{
			FirstName: normalized.FirstName,
			LastName:  normalized.LastName,
		},
		Address:   normalized.Address,
		City:      normalized.City,
		Telephone: normalized.Telephone,
	}
	if err := db.SaveOwner(s.database, owner); err != nil {
		return OwnerResult{}, err
	}
	return OwnerResult{Category: Success, Owner: owner}, nil
}

func (s *OwnerService) UpdateOwner(ownerID int64, input OwnerInput) (OwnerResult, error) {
	existing, err := db.FindOwnerByID(s.database, ownerID)
	if err != nil {
		return OwnerResult{}, err
	}
	if existing == nil {
		return OwnerResult{Category: NotFound}, nil
	}
	normalized, field := normalizeOwnerInput(input)
	if field != "" {
		return OwnerResult{Category: ValidationError, Field: field}, nil
	}
	owner := &models.Owner{
		Person: models.Person{
			BaseEntity: models.BaseEntity{ID: existing.ID},
			FirstName:  normalized.FirstName,
			LastName:   normalized.LastName,
		},
		Address:   normalized.Address,
		City:      normalized.City,
		Telephone: normalized.Telephone,
		Pets:      existing.Pets,
	}
	if err := db.SaveOwner(s.database, owner); err != nil {
		return OwnerResult{}, err
	}
	return OwnerResult{Category: Success, Owner: owner}, nil
}

func normalizeOwnerInput(input OwnerInput) (OwnerInput, string) {
	input.FirstName = trimASCIIWhitespace(input.FirstName)
	input.LastName = trimASCIIWhitespace(input.LastName)
	input.Address = trimASCIIWhitespace(input.Address)
	input.City = trimASCIIWhitespace(input.City)
	if input.FirstName == "" {
		return input, "firstName"
	}
	if input.LastName == "" {
		return input, "lastName"
	}
	if input.Address == "" {
		return input, "address"
	}
	if input.City == "" {
		return input, "city"
	}
	if !isASCIIPhone(input.Telephone) {
		return input, "telephone"
	}
	return input, ""
}
