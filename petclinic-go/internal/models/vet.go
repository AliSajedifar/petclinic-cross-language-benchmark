package models

// Vet mirrors Vet extends Person.
type Vet struct {
	Person
	Specialties []*Specialty // mirrors getSpecialties(): sorted by name
}

// GetNrOfSpecialties mirrors Vet.getNrOfSpecialties().
func (v *Vet) GetNrOfSpecialties() int {
	return len(v.Specialties)
}
