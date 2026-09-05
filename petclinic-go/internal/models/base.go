package models

// BaseEntity mirrors org.springframework.samples.petclinic.model.BaseEntity:
// just an id and an IsNew() check.
type BaseEntity struct {
	ID int64
}

// IsNew mirrors BaseEntity.isNew(): true until the row has been saved
// (id 0 is Go's zero value, standing in for Java's null id).
func (b BaseEntity) IsNew() bool {
	return b.ID == 0
}

// NamedEntity mirrors NamedEntity extends BaseEntity: adds a Name.
// PetType, Specialty, and Pet (matching the real Java hierarchy) embed this.
type NamedEntity struct {
	BaseEntity
	Name string
}

// Person mirrors Person extends BaseEntity: adds FirstName/LastName.
// Owner and Vet embed this.
type Person struct {
	BaseEntity
	FirstName string
	LastName  string
}

// FullName mirrors the FirstName+LastName display used throughout the views.
func (p Person) FullName() string {
	return p.FirstName + " " + p.LastName
}
