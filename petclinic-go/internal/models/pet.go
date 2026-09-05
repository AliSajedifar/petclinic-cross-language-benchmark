package models

// Pet mirrors Pet extends NamedEntity (Java's actual hierarchy - not
// BaseEntity directly, the name field is inherited from NamedEntity).
type Pet struct {
	NamedEntity
	BirthDate string // YYYY-MM-DD
	TypeID    int64
	OwnerID   int64
	Type      *PetType
	Visits    []*Visit // mirrors @OrderBy("date ASC") - callers keep this sorted oldest-first
}

// AddVisit mirrors Pet.addVisit(visit).
func (p *Pet) AddVisit(v *Visit) {
	v.PetID = p.ID
	p.Visits = append(p.Visits, v)
}
