from datetime import date
from app.extensions import db
from app.models import Owner, Pet, PetType


def test_welcome_page(client):
    resp = client.get("/")
    assert resp.status_code == 200
    assert b"Welcome to PetClinic" in resp.data


def test_create_owner(app, client):
    resp = client.post(
        "/owners/new",
        data={
            "first_name": "Jean",
            "last_name": "Coleman",
            "address": "105 N. Lake St.",
            "city": "Monona",
            "telephone": "6085552654",
        },
        follow_redirects=True,
    )
    assert resp.status_code == 200
    with app.app_context():
        owner = Owner.query.filter_by(last_name="Coleman").first()
        assert owner is not None
        assert owner.city == "Monona"


def test_find_owner_by_last_name(app, client):
    with app.app_context():
        db.session.add(Owner(first_name="Betty", last_name="Davis",
                              address="638 Cardinal Ave.", city="Sun Prairie",
                              telephone="6085551749"))
        db.session.commit()

    resp = client.get("/owners?lastName=Davis", follow_redirects=True)
    assert resp.status_code == 200
    assert b"Betty Davis" in resp.data


def test_add_pet_to_owner(app, client):
    with app.app_context():
        owner = Owner(first_name="George", last_name="Franklin",
                       address="110 W. Liberty St.", city="Madison",
                       telephone="6085551023")
        db.session.add(owner)
        db.session.commit()
        owner_id = owner.id
        dog_type_id = PetType.query.filter_by(name="dog").first().id

    resp = client.post(
        f"/owners/{owner_id}/pets/new",
        data={"name": "Rex", "birth_date": "2020-01-01", "type_id": dog_type_id},
        follow_redirects=True,
    )
    assert resp.status_code == 200
    with app.app_context():
        pet = Pet.query.filter_by(name="Rex").first()
        assert pet is not None
        assert pet.owner_id == owner_id


def test_owner_not_found_returns_404(client):
    resp = client.get("/owners/9999")
    assert resp.status_code == 404


def test_search_is_prefix_match_not_substring(app, client):
    """Mirrors OwnerRepository.findByLastNameStartingWith: a PREFIX match.
    Searching 'avis' should NOT find 'Davis' (that would be a substring match)."""
    with app.app_context():
        db.session.add(Owner(first_name="Betty", last_name="Davis",
                              address="638 Cardinal Ave.", city="Sun Prairie",
                              telephone="6085551749"))
        db.session.commit()

    resp = client.get("/owners?lastName=avis")
    assert resp.status_code == 200
    assert b"Betty Davis" not in resp.data  # substring shouldn't match

    resp2 = client.get("/owners?lastName=Dav", follow_redirects=True)
    assert b"Betty Davis" in resp2.data  # prefix should match


def test_owners_pagination(app, client):
    with app.app_context():
        for i in range(7):
            db.session.add(Owner(first_name=f"O{i}", last_name=f"Z{i}",
                                  address="1 Main St.", city="Madison",
                                  telephone="6085550000"))
        db.session.commit()

    resp = client.get("/owners")
    assert resp.status_code == 200
    assert b"Page 1 of 2" in resp.data


def test_owner_model_get_pet_and_add_pet():
    """Mirrors Owner.getPet()/addPet() directly, same as the Java unit tests do."""
    owner = Owner(first_name="Eduardo", last_name="Rodriquez",
                   address="2693 Commerce St.", city="McFarland", telephone="6085558763")
    pet_type = PetType(name="dog")
    rosy = Pet(name="Rosy", birth_date=date(2011, 4, 17), type=pet_type)
    owner.add_pet(rosy)

    assert owner.get_pet("rosy") is rosy  # case-insensitive lookup
    assert owner.get_pet("Nonexistent") is None


def test_duplicate_pet_name_rejected(app, client):
    """Mirrors Java's Owner.getPet(name, true) duplicate check in PetController."""
    with app.app_context():
        owner = Owner(first_name="Jean", last_name="Coleman",
                       address="105 N. Lake St.", city="Monona",
                       telephone="6085552654")
        db.session.add(owner)
        db.session.commit()
        owner_id = owner.id
        cat_type_id = PetType.query.filter_by(name="cat").first().id
        db.session.add(Pet(name="Samantha", birth_date=date(2012, 9, 4),
                            type_id=cat_type_id, owner_id=owner_id))
        db.session.commit()

    # same name, different case -> should be rejected, not created
    resp = client.post(
        f"/owners/{owner_id}/pets/new",
        data={"name": "samantha", "birth_date": "2020-01-01", "type_id": cat_type_id},
    )
    assert resp.status_code == 200  # re-renders form, no redirect
    assert b"already exists" in resp.data
    with app.app_context():
        assert Pet.query.filter_by(owner_id=owner_id).count() == 1
