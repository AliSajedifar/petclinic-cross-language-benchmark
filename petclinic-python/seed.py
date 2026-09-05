from datetime import date

from app import create_app
from app.extensions import db
from app.models import Owner, Pet, PetType, Specialty, Vet, Visit, vet_specialties


PET_TYPES = (
    (1, "cat"),
    (2, "dog"),
    (3, "lizard"),
    (4, "snake"),
    (5, "bird"),
    (6, "hamster"),
)

SPECIALTIES = (
    (1, "radiology"),
    (2, "surgery"),
    (3, "dentistry"),
)

VETS = (
    (1, "James", "Carter"),
    (2, "Helen", "Leary"),
    (3, "Linda", "Douglas"),
    (4, "Rafael", "Ortega"),
    (5, "Henry", "Stevens"),
    (6, "Sharon", "Jenkins"),
)

VET_SPECIALTIES = ((2, 1), (3, 2), (3, 3), (4, 2), (5, 1))

OWNERS = (
    (1, "George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023"),
    (2, "Betty", "Davis", "638 Cardinal Ave.", "Sun Prairie", "6085551749"),
    (3, "Eduardo", "Rodriquez", "2693 Commerce St.", "McFarland", "6085558763"),
    (4, "Harold", "Davis", "563 Friendly St.", "Windsor", "6085553198"),
    (5, "Peter", "McTavish", "2387 S. Fair Way", "Madison", "6085552765"),
    (6, "Jean", "Coleman", "105 N. Lake St.", "Monona", "6085552654"),
    (7, "Jeff", "Black", "1450 Oak Blvd.", "Monona", "6085555387"),
    (8, "Maria", "Escobito", "345 Maple St.", "Madison", "6085557683"),
    (9, "David", "Schroeder", "2749 Blackhawk Trail", "Madison", "6085559435"),
    (10, "Carlos", "Estaban", "2335 Independence La.", "Waunakee", "6085555487"),
)

PETS = (
    (1, 1, "Leo", "2010-09-07", 1),
    (2, 2, "Basil", "2012-08-06", 6),
    (3, 3, "Rosy", "2011-04-17", 2),
    (4, 3, "Jewel", "2010-03-07", 2),
    (5, 4, "Iggy", "2010-11-30", 3),
    (6, 5, "George", "2010-01-20", 4),
    (7, 6, "Samantha", "2012-09-04", 1),
    (8, 6, "Max", "2012-09-04", 1),
    (9, 7, "Lucky", "2011-08-06", 5),
    (10, 8, "Mulligan", "2007-02-24", 2),
    (11, 9, "Freddy", "2010-03-09", 5),
    (12, 10, "Lucky", "2010-06-24", 2),
    (13, 10, "Sly", "2012-06-08", 1),
)

VISITS = (
    (1, 7, "2013-01-01", "rabies shot"),
    (2, 8, "2013-01-02", "rabies shot"),
    (3, 8, "2013-01-03", "neutered"),
    (4, 7, "2013-01-04", "spayed"),
)


def reset_to_frozen_seed(session):
    session.rollback()
    try:
        session.execute(vet_specialties.delete())
        session.query(Visit).delete(synchronize_session=False)
        session.query(Pet).delete(synchronize_session=False)
        session.query(Owner).delete(synchronize_session=False)
        session.query(Vet).delete(synchronize_session=False)
        session.query(Specialty).delete(synchronize_session=False)
        session.query(PetType).delete(synchronize_session=False)
        session.expunge_all()

        pet_types = {
            row_id: PetType(id=row_id, name=name)
            for row_id, name in PET_TYPES
        }
        specialties = {
            row_id: Specialty(id=row_id, name=name)
            for row_id, name in SPECIALTIES
        }
        vets = {
            row_id: Vet(id=row_id, first_name=first_name, last_name=last_name)
            for row_id, first_name, last_name in VETS
        }
        for vet_id, specialty_id in VET_SPECIALTIES:
            vets[vet_id].specialties.append(specialties[specialty_id])

        owners = [
            Owner(
                id=row_id,
                first_name=first_name,
                last_name=last_name,
                address=address,
                city=city,
                telephone=telephone,
            )
            for row_id, first_name, last_name, address, city, telephone in OWNERS
        ]
        pets = [
            Pet(
                id=row_id,
                owner_id=owner_id,
                name=name,
                birth_date=date.fromisoformat(birth_date),
                type_id=pet_type_id,
            )
            for row_id, owner_id, name, birth_date, pet_type_id in PETS
        ]
        visits = [
            Visit(
                id=row_id,
                pet_id=pet_id,
                visit_date=date.fromisoformat(visit_date),
                description=description,
            )
            for row_id, pet_id, visit_date, description in VISITS
        ]

        session.add_all(tuple(pet_types.values()))
        session.add_all(tuple(specialties.values()))
        session.add_all(tuple(vets.values()))
        session.add_all(owners)
        session.add_all(pets)
        session.add_all(visits)
        session.commit()
    except Exception:
        session.rollback()
        raise


def main():
    app = create_app()
    with app.app_context():
        reset_to_frozen_seed(db.session)
    print("Database reset to the controlled PetClinic seed.")


if __name__ == "__main__":
    main()
