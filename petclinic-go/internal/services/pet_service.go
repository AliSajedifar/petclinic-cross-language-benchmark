package services

import (
	"database/sql"

	"petclinic-go/internal/db"
	"petclinic-go/internal/models"
)

type PetService struct {
	database *sql.DB
	clock    Clock
}

func NewPetService(database *sql.DB, clock Clock) *PetService {
	return &PetService{database: database, clock: clock}
}

func (s *PetService) CreatePet(ownerID int64, input PetInput) (PetResult, error) {
	owner, err := db.FindOwnerByID(s.database, ownerID)
	if err != nil {
		return PetResult{}, err
	}
	if owner == nil {
		return PetResult{Category: NotFound}, nil
	}
	normalized, petType, field, err := s.validatePetInput(input)
	if err != nil {
		return PetResult{}, err
	}
	if field != "" {
		return PetResult{Category: ValidationError, Field: field}, nil
	}
	if duplicatePetName(owner, normalized.Name, 0) {
		return PetResult{Category: Conflict, Field: "name"}, nil
	}
	pet := &models.Pet{
		NamedEntity: models.NamedEntity{Name: normalized.Name},
		BirthDate:   normalized.BirthDate,
		TypeID:      normalized.PetTypeID,
		OwnerID:     owner.ID,
		Type:        petType,
	}
	if err := db.SavePet(s.database, pet); err != nil {
		return PetResult{}, err
	}
	return PetResult{Category: Success, Pet: pet}, nil
}

func (s *PetService) UpdatePet(ownerID, petID int64, input PetInput) (PetResult, error) {
	owner, err := db.FindOwnerByID(s.database, ownerID)
	if err != nil {
		return PetResult{}, err
	}
	if owner == nil {
		return PetResult{Category: NotFound}, nil
	}
	existing := owner.GetPetByID(petID)
	if existing == nil {
		return PetResult{Category: NotFound}, nil
	}
	normalized, petType, field, err := s.validatePetInput(input)
	if err != nil {
		return PetResult{}, err
	}
	if field != "" {
		return PetResult{Category: ValidationError, Field: field}, nil
	}
	if duplicatePetName(owner, normalized.Name, existing.ID) {
		return PetResult{Category: Conflict, Field: "name"}, nil
	}
	pet := &models.Pet{
		NamedEntity: models.NamedEntity{
			BaseEntity: models.BaseEntity{ID: existing.ID},
			Name:       normalized.Name,
		},
		BirthDate: normalized.BirthDate,
		TypeID:    normalized.PetTypeID,
		OwnerID:   owner.ID,
		Type:      petType,
		Visits:    existing.Visits,
	}
	if err := db.SavePet(s.database, pet); err != nil {
		return PetResult{}, err
	}
	return PetResult{Category: Success, Pet: pet}, nil
}

func (s *PetService) validatePetInput(input PetInput) (PetInput, *models.PetType, string, error) {
	input.Name = trimASCIIWhitespace(input.Name)
	if input.Name == "" {
		return input, nil, "name", nil
	}
	birthDate, valid := isGregorianDate(input.BirthDate)
	if !valid || birthDate.After(s.clock().UTC()) {
		return input, nil, "birthDate", nil
	}
	if input.PetTypeID < 1 {
		return input, nil, "petTypeId", nil
	}
	petType, err := db.FindPetTypeByID(s.database, input.PetTypeID)
	if err != nil {
		return input, nil, "", err
	}
	if petType == nil {
		return input, nil, "petTypeId", nil
	}
	return input, petType, "", nil
}

func duplicatePetName(owner *models.Owner, name string, exemptID int64) bool {
	foldedName := asciiFold(name)
	for _, pet := range owner.Pets {
		if pet.ID != exemptID && asciiFold(pet.Name) == foldedName {
			return true
		}
	}
	return false
}
