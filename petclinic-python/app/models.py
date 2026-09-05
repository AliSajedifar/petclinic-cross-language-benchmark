from datetime import date
from app.extensions import db


# ---------------------------------------------------------------------------
# Base classes — mirror org.springframework.samples.petclinic.model
# (BaseEntity, NamedEntity, Person are @MappedSuperclass in Java: abstract
# base classes whose fields are folded into the subclass's own table, not
# separate tables of their own. Plain mixins do the same thing here.)
# ---------------------------------------------------------------------------

class BaseEntity:
    """Mirrors model.BaseEntity: just an id and an isNew() check."""
    id = db.Column(db.Integer, primary_key=True)

    @property
    def is_new(self):
        """Mirrors BaseEntity.isNew()."""
        return self.id is None


class NamedEntity(BaseEntity):
    """Mirrors model.NamedEntity: adds a `name`. PetType and Specialty extend this
    (and so does Pet — Java's Pet also extends NamedEntity). Note: Java does NOT
    enforce global uniqueness on this column at the entity level — pet names like
    "Lucky" legitimately repeat across different owners in the real sample data.
    Only PetType/Specialty add their own uniqueness below."""
    name = db.Column(db.String(80), nullable=False)

    def __repr__(self):
        return self.name


class Person(BaseEntity):
    """Mirrors model.Person: adds firstName/lastName. Owner and Vet extend this."""
    first_name = db.Column(db.String(30), nullable=False)
    last_name = db.Column(db.String(30), nullable=False)

    @property
    def full_name(self):
        return f"{self.first_name} {self.last_name}"


# ---------------------------------------------------------------------------
# vets / specialties  (mirrors org.springframework.samples.petclinic.vet)
# ---------------------------------------------------------------------------

vet_specialties = db.Table(
    "vet_specialties",
    db.Column("vet_id", db.Integer, db.ForeignKey("vets.id"), primary_key=True),
    db.Column("specialty_id", db.Integer, db.ForeignKey("specialties.id"), primary_key=True),
)


class Specialty(NamedEntity, db.Model):
    __tablename__ = "specialties"
    __table_args__ = (db.UniqueConstraint("name"),)


class Vet(Person, db.Model):
    __tablename__ = "vets"

    specialties = db.relationship(
        "Specialty", secondary=vet_specialties, backref="vets", order_by="Specialty.name"
    )

    def get_nr_of_specialties(self):
        """Mirrors Vet.getNrOfSpecialties()."""
        return len(self.specialties)


# ---------------------------------------------------------------------------
# owners / pets / visits  (mirrors org.springframework.samples.petclinic.owner)
# ---------------------------------------------------------------------------

class PetType(NamedEntity, db.Model):
    __tablename__ = "pet_types"
    __table_args__ = (db.UniqueConstraint("name"),)


class Owner(Person, db.Model):
    __tablename__ = "owners"

    address = db.Column(db.String(255), nullable=False)
    city = db.Column(db.String(80), nullable=False)
    telephone = db.Column(db.String(20), nullable=False)

    pets = db.relationship(
        "Pet", backref="owner", cascade="all, delete-orphan", order_by="Pet.name"
    )

    def add_pet(self, pet):
        """Mirrors Owner.addPet(pet): only attaches pets that aren't saved yet."""
        if pet.is_new:
            self.pets.append(pet)

    def get_pet(self, name, ignore_new=False):
        """Mirrors Owner.getPet(name, ignoreNew): case-insensitive name lookup,
        optionally skipping pets that haven't been saved yet."""
        name = name.lower()
        for pet in self.pets:
            comp_name = pet.name
            if comp_name and comp_name.lower() == name:
                if not ignore_new or not pet.is_new:
                    return pet
        return None

    def get_pet_by_id(self, pet_id):
        """Mirrors Owner.getPet(Integer id)."""
        for pet in self.pets:
            if not pet.is_new and pet.id == pet_id:
                return pet
        return None

    def add_visit(self, pet_id, visit):
        """Mirrors Owner.addVisit(petId, visit)."""
        assert pet_id is not None, "Pet identifier must not be None!"
        assert visit is not None, "Visit must not be None!"
        pet = self.get_pet_by_id(pet_id)
        assert pet is not None, "Invalid Pet identifier!"
        pet.add_visit(visit)


class Pet(NamedEntity, db.Model):
    __tablename__ = "pets"
    __table_args__ = (
        db.UniqueConstraint("owner_id", "name", name="unique_owner_pet_name"),
    )

    birth_date = db.Column(db.Date, nullable=False, default=date.today)

    type_id = db.Column(db.Integer, db.ForeignKey("pet_types.id"), nullable=False)
    owner_id = db.Column(db.Integer, db.ForeignKey("owners.id"), nullable=False)

    type = db.relationship("PetType")
    visits = db.relationship(
        "Visit", backref="pet", cascade="all, delete-orphan", order_by="Visit.visit_date.asc()"
    )

    def add_visit(self, visit):
        """Mirrors Pet.addVisit(visit)."""
        self.visits.append(visit)


class Visit(BaseEntity, db.Model):
    __tablename__ = "visits"

    visit_date = db.Column(db.Date, nullable=False, default=date.today)
    description = db.Column(db.String(255), nullable=False)

    pet_id = db.Column(db.Integer, db.ForeignKey("pets.id"), nullable=False)
