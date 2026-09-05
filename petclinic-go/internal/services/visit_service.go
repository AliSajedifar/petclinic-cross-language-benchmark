package services

import (
	"database/sql"

	"petclinic-go/internal/db"
	"petclinic-go/internal/models"
)

type VisitService struct {
	database *sql.DB
	clock    Clock
}

func NewVisitService(database *sql.DB, clock Clock) *VisitService {
	return &VisitService{database: database, clock: clock}
}

func (s *VisitService) CreateVisit(ownerID, petID int64, input VisitInput) (VisitResult, error) {
	var owner *models.Owner
	owner, err := db.FindOwnerByID(s.database, ownerID)
	if err != nil {
		return VisitResult{}, err
	}
	if owner == nil {
		return VisitResult{Category: NotFound}, nil
	}
	var pet *models.Pet = owner.GetPetByID(petID)
	if pet == nil {
		return VisitResult{Category: NotFound}, nil
	}
	visitDate, valid := isGregorianDate(input.Date)
	if !valid || !visitDate.After(s.clock().UTC()) {
		return VisitResult{Category: ValidationError, Field: "date"}, nil
	}
	description := trimASCIIWhitespace(input.Description)
	if description == "" {
		return VisitResult{Category: ValidationError, Field: "description"}, nil
	}
	visit := &models.Visit{
		VisitDate:   input.Date,
		Description: description,
		PetID:       pet.ID,
	}
	if err := db.SaveVisit(s.database, visit); err != nil {
		return VisitResult{}, err
	}
	return VisitResult{Category: Success, Visit: visit}, nil
}
