package models

import (
	"errors"
	"strings"
)

// Owner mirrors Owner extends Person.
type Owner struct {
	Person
	Address   string
	City      string
	Telephone string
	Pets      []*Pet // mirrors getPets(): ordered by name
}

// AddPet mirrors Owner.addPet(pet): only attaches pets that aren't saved yet.
func (o *Owner) AddPet(p *Pet) {
	if p.IsNew() {
		p.OwnerID = o.ID
		o.Pets = append(o.Pets, p)
	}
}

// GetPet mirrors Owner.getPet(name, ignoreNew): case-insensitive name lookup,
// optionally skipping pets that haven't been saved yet.
func (o *Owner) GetPet(name string, ignoreNew bool) *Pet {
	lower := strings.ToLower(name)
	for _, p := range o.Pets {
		if p.Name != "" && strings.ToLower(p.Name) == lower {
			if !ignoreNew || !p.IsNew() {
				return p
			}
		}
	}
	return nil
}

// GetPetByID mirrors Owner.getPet(Integer id).
func (o *Owner) GetPetByID(id int64) *Pet {
	for _, p := range o.Pets {
		if !p.IsNew() && p.ID == id {
			return p
		}
	}
	return nil
}

// AddVisit mirrors Owner.addVisit(petId, visit).
func (o *Owner) AddVisit(petID int64, v *Visit) error {
	if petID == 0 {
		return errors.New("pet identifier must not be null")
	}
	if v == nil {
		return errors.New("visit must not be null")
	}
	p := o.GetPetByID(petID)
	if p == nil {
		return errors.New("invalid pet identifier")
	}
	p.AddVisit(v)
	return nil
}
