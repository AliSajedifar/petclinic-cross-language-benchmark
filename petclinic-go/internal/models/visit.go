package models

// Visit mirrors Visit extends BaseEntity.
type Visit struct {
	BaseEntity
	VisitDate   string // YYYY-MM-DD
	Description string
	PetID       int64
}
