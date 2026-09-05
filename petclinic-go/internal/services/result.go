package services

import "petclinic-go/internal/models"

const PageSize = 5

type Category string

const (
	Success         Category = "SUCCESS"
	NotFound       Category = "NOT_FOUND"
	ValidationError Category = "VALIDATION_ERROR"
	Conflict        Category = "CONFLICT"
)

type OwnerInput struct {
	FirstName string
	LastName  string
	Address   string
	City      string
	Telephone string
}

type PetInput struct {
	Name      string
	BirthDate string
	PetTypeID int64
}

type VisitInput struct {
	Date        string
	Description string
}

type OwnerResult struct {
	Category Category
	Owner    *models.Owner
	Field    string
}

type OwnerPageResult struct {
	Category   Category
	Items      []*models.Owner
	TotalItems int
	Page       int
	PageSize   int
	TotalPages int
	Field      string
}

type PetResult struct {
	Category Category
	Pet      *models.Pet
	Field    string
}

type VisitResult struct {
	Category Category
	Visit    *models.Visit
	Field    string
}

type VetPageResult struct {
	Category   Category
	Items      []*models.Vet
	TotalItems int
	Page       int
	PageSize   int
	TotalPages int
	Field      string
}
