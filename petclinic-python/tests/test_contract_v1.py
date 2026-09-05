from datetime import date

import pytest
from sqlalchemy import select

from app.extensions import db
from app.models import Owner, Pet, PetType, Specialty, Vet, Visit, vet_specialties
from app.services.owner_service import OwnerService
from app.services.pet_service import PetService
from app.services.result import ResultCategory
from app.services.visit_service import VisitService
from app.services.vet_service import VetService
from seed import reset_to_frozen_seed


CASE_IDS = [f"TC-{number:02d}" for number in range(1, 21)]


def _canonical_state():
    return {
        "pet_types": tuple(
            (row.id, row.name)
            for row in db.session.query(PetType).order_by(PetType.id).all()
        ),
        "specialties": tuple(
            (row.id, row.name)
            for row in db.session.query(Specialty).order_by(Specialty.id).all()
        ),
        "vets": tuple(
            (row.id, row.first_name, row.last_name)
            for row in db.session.query(Vet).order_by(Vet.id).all()
        ),
        "vet_specialties": tuple(
            sorted(
                (row.vet_id, row.specialty_id)
                for row in db.session.execute(select(
                    vet_specialties.c.vet_id,
                    vet_specialties.c.specialty_id,
                ))
            )
        ),
        "owners": tuple(
            (row.id, row.first_name, row.last_name, row.address, row.city, row.telephone)
            for row in db.session.query(Owner).order_by(Owner.id).all()
        ),
        "pets": tuple(
            (row.id, row.owner_id, row.name, row.birth_date.isoformat(), row.type_id)
            for row in db.session.query(Pet).order_by(Pet.id).all()
        ),
        "visits": tuple(
            (row.id, row.pet_id, row.visit_date.isoformat(), row.description)
            for row in db.session.query(Visit).order_by(Visit.id).all()
        ),
    }


def _mutation_count(before, after):
    count = 0
    for table_name in before:
        before_rows = before[table_name]
        after_rows = after[table_name]
        if table_name == "vet_specialties":
            before_map = {row[:2]: row for row in before_rows}
            after_map = {row[:2]: row for row in after_rows}
        else:
            before_map = {row[0]: row for row in before_rows}
            after_map = {row[0]: row for row in after_rows}
        keys = set(before_map) | set(after_map)
        count += sum(before_map.get(key) != after_map.get(key) for key in keys)
    return count


def _assert_success(result):
    assert result.category is ResultCategory.SUCCESS
    assert result.field is None


def _owner_row(owner):
    return (owner.id, owner.first_name, owner.last_name, owner.address, owner.city, owner.telephone)


def _pet_row(pet):
    return (pet.id, pet.owner_id, pet.name, pet.birth_date.isoformat(), pet.type_id)


def _assert_one_row_change(before, table, expected_row):
    # The entire changed row is an independent contract literal supplied by the caller.
    expected = dict(before)
    expected[table] = tuple(sorted(
        tuple(row for row in before[table] if row[0] != expected_row[0]) + (expected_row,)
    ))
    after = _canonical_state()
    assert after == expected
    assert _mutation_count(before, after) == 1


def _case_01(client):
    before = _canonical_state()
    result = OwnerService(db.session).search_owners("Fran", 1)
    _assert_success(result)
    assert [owner.id for owner in result.data.items] == [1]
    assert (result.data.total_items, result.data.page, result.data.page_size, result.data.total_pages) == (
        1, 1, 5, 1
    )
    assert _mutation_count(before, _canonical_state()) == 0


def _case_02(client):
    before = _canonical_state()
    results = [OwnerService(db.session).search_owners(prefix, 1) for prefix in ("%", "_", "\\")]
    assert [result.category for result in results] == [ResultCategory.SUCCESS] * 3
    assert [[owner.id for owner in result.data.items] for result in results] == [[], [], []]
    assert _mutation_count(before, _canonical_state()) == 0


def _case_03(client):
    before = _canonical_state()
    service = OwnerService(db.session)
    expected_ids = ([7, 6, 2, 4, 8], [10, 1, 5, 3, 9], [])
    expected_owners = {row[0]: row for row in _expected_seed_state()["owners"]}
    first_run = []
    for run in range(2):
        for page, ids in enumerate(expected_ids, start=1):
            result = service.search_owners("", page)
            _assert_success(result)
            rows = tuple(_owner_row(owner) for owner in result.data.items)
            metadata = (
                result.data.total_items, result.data.page,
                result.data.page_size, result.data.total_pages,
            )
            assert [owner.id for owner in result.data.items] == ids
            assert rows == tuple(expected_owners[owner_id] for owner_id in ids)
            assert metadata == (10, page, 5, 2)
            if run == 0:
                first_run.append((result.category, rows, metadata))
            else:
                assert (result.category, rows, metadata) == first_run[page - 1]
            assert _canonical_state() == before


def _case_04(client):
    before = _canonical_state()
    result = OwnerService(db.session).create_owner({
        "firstName": "  Alice  ",
        "lastName": "Zephyr",
        "address": "  1 Main St.  ",
        "city": "Madison",
        "telephone": "6085550000",
    })
    _assert_success(result)
    assert (
        result.data.id,
        result.data.first_name,
        result.data.last_name,
        result.data.address,
        result.data.city,
        result.data.telephone,
    ) == (11, "Alice", "Zephyr", "1 Main St.", "Madison", "6085550000")
    assert db.session.query(Owner).count() == 11
    _assert_one_row_change(before, "owners", (11, "Alice", "Zephyr", "1 Main St.", "Madison", "6085550000"))


def _case_05(client):
    before = _canonical_state()
    result = OwnerService(db.session).update_owner(1, {
        "firstName": "George",
        "lastName": "Franklin",
        "address": "111 Liberty St.",
        "city": "Madison",
        "telephone": "6085551023",
    })
    _assert_success(result)
    assert db.session.query(Owner).count() == 10
    expected = (1, "George", "Franklin", "111 Liberty St.", "Madison", "6085551023")
    assert _owner_row(result.data) == expected
    _assert_one_row_change(before, "owners", expected)


def _case_06(client):
    before = _canonical_state()
    result = OwnerService(db.session).create_owner({
        "firstName": "Alice",
        "lastName": "Zephyr",
        "address": "1 Main St.",
        "city": "Madison",
        "telephone": "123456789\u0660",
    })
    assert result.category is ResultCategory.VALIDATION_ERROR
    assert result.field == "telephone"
    assert db.session.query(Owner).count() == 10
    assert _canonical_state() == before


def _case_07(client):
    before = _canonical_state()
    owner_result = OwnerService(db.session).get_owner(999)
    pet_result = PetService(db.session).update_pet(1, 999, {
        "name": "Ghost", "birthDate": "2020-01-01", "petTypeId": 1,
    })
    visit_result = VisitService(db.session).create_visit(999, 1, {
        "date": "2026-09-05", "description": "checkup",
    })
    assert [owner_result.category, pet_result.category, visit_result.category] == [
        ResultCategory.NOT_FOUND,
        ResultCategory.NOT_FOUND,
        ResultCategory.NOT_FOUND,
    ]
    responses = [
        client.get("/owners/999"),
        client.post("/owners/1/pets/999/edit", data={
            "name": "Ghost", "birth_date": "2020-01-01", "type_id": "1",
        }),
        client.post("/owners/999/pets/1/visits/new", data={
            "visit_date": "2026-09-05", "description": "checkup",
        }),
    ]
    assert [response.status_code for response in responses] == [404, 404, 404]
    assert _canonical_state() == before


def _case_08(client):
    before = _canonical_state()
    result = PetService(db.session).create_pet(1, {
        "name": "Nova", "birthDate": "2026-09-04", "petTypeId": 2,
    })
    _assert_success(result)
    assert (
        result.data.id,
        result.data.owner_id,
        result.data.name,
        result.data.birth_date.isoformat(),
        result.data.type_id,
    ) == (14, 1, "Nova", "2026-09-04", 2)
    assert db.session.query(Pet).count() == 14
    _assert_one_row_change(before, "pets", (14, 1, "Nova", "2026-09-04", 2))


def _case_09(client):
    before = _canonical_state()
    result = PetService(db.session).update_pet(1, 1, {
        "name": "lEO", "birthDate": "2010-09-07", "petTypeId": 1,
    })
    _assert_success(result)
    assert (
        result.data.id,
        result.data.owner_id,
        result.data.name,
        result.data.birth_date.isoformat(),
        result.data.type_id,
    ) == (1, 1, "lEO", "2010-09-07", 1)
    assert db.session.query(Pet).count() == 13
    _assert_one_row_change(before, "pets", (1, 1, "lEO", "2010-09-07", 1))


def _case_10(client):
    before = _canonical_state()
    result = PetService(db.session).update_pet(1, 2, {
        "name": "BasilAudit", "birthDate": "2012-08-06", "petTypeId": 6,
    })
    assert result.category is ResultCategory.NOT_FOUND
    assert result.data is None
    get_response = client.get("/owners/1/pets/2/edit")
    post_response = client.post("/owners/1/pets/2/edit", data={
        "name": "BasilAudit", "birth_date": "2012-08-06", "type_id": "6",
    })
    assert [get_response.status_code, post_response.status_code] == [404, 404]
    assert b"Basil" not in get_response.data
    assert b"Basil" not in post_response.data
    assert _canonical_state() == before


def _case_11(client):
    before = _canonical_state()
    result = PetService(db.session).create_pet(1, {
        "name": "lEO", "birthDate": "2020-01-01", "petTypeId": 1,
    })
    assert result.category is ResultCategory.CONFLICT
    assert result.field == "name"
    assert db.session.query(Pet).count() == 13
    assert _canonical_state() == before


def _case_12(client):
    before = _canonical_state()
    result = PetService(db.session).create_pet(1, {
        "name": "Nova", "birthDate": "2026-09-05", "petTypeId": 1,
    })
    assert result.category is ResultCategory.VALIDATION_ERROR
    assert result.field == "birthDate"
    assert db.session.query(Pet).count() == 13
    assert _canonical_state() == before


def _case_13(client):
    before = _canonical_state()
    result = PetService(db.session).create_pet(1, {
        "name": "Nova", "birthDate": "2026-09-04", "petTypeId": 999,
    })
    assert result.category is ResultCategory.VALIDATION_ERROR
    assert result.field == "petTypeId"
    assert db.session.query(Pet).count() == 13
    assert _canonical_state() == before


def _case_14(client):
    before = _canonical_state()
    result = VisitService(db.session).create_visit(6, 7, {
        "date": "2026-09-05", "description": "  checkup  ",
    })
    _assert_success(result)
    assert (
        result.data.id,
        result.data.pet_id,
        result.data.visit_date.isoformat(),
        result.data.description,
    ) == (5, 7, "2026-09-05", "checkup")
    assert db.session.query(Visit).count() == 5
    _assert_one_row_change(before, "visits", (5, 7, "2026-09-05", "checkup"))


def _case_15(client):
    before = _canonical_state()
    result = VisitService(db.session).create_visit(6, 7, {
        "date": "2026-09-04", "description": "checkup",
    })
    assert result.category is ResultCategory.VALIDATION_ERROR
    assert result.field == "date"
    assert db.session.query(Visit).count() == 4
    assert _canonical_state() == before


def _case_16(client):
    before = _canonical_state()
    result = VisitService(db.session).create_visit(1, 2, {
        "date": "2026-09-05", "description": "checkup",
    })
    assert result.category is ResultCategory.NOT_FOUND
    assert result.data is None
    get_response = client.get("/owners/1/pets/2/visits/new")
    post_response = client.post("/owners/1/pets/2/visits/new", data={
        "visit_date": "2026-09-05", "description": "checkup",
    })
    assert [get_response.status_code, post_response.status_code] == [404, 404]
    assert b"Basil" not in get_response.data
    assert b"Basil" not in post_response.data
    assert db.session.query(Visit).count() == 4
    assert _canonical_state() == before


def _expected_vet_json():
    return {
        "vetList": [
            {"id": 1, "firstName": "James", "lastName": "Carter", "specialties": []},
            {
                "id": 3,
                "firstName": "Linda",
                "lastName": "Douglas",
                "specialties": [
                    {"id": 3, "name": "dentistry"},
                    {"id": 2, "name": "surgery"},
                ],
            },
            {"id": 6, "firstName": "Sharon", "lastName": "Jenkins", "specialties": []},
            {
                "id": 2,
                "firstName": "Helen",
                "lastName": "Leary",
                "specialties": [{"id": 1, "name": "radiology"}],
            },
            {
                "id": 4,
                "firstName": "Rafael",
                "lastName": "Ortega",
                "specialties": [{"id": 2, "name": "surgery"}],
            },
        ]
    }


def _case_17(client):
    before = _canonical_state()
    result = VetService(db.session).list_vets(1)
    _assert_success(result)
    assert [vet.id for vet in result.data.items] == [1, 3, 6, 2, 4]
    assert [[specialty.id for specialty in vet.specialties] for vet in result.data.items] == [
        [], [3, 2], [], [1], [2]
    ]
    assert (result.data.total_items, result.data.page, result.data.page_size, result.data.total_pages) == (6, 1, 5, 2)
    assert [{
        "id": vet.id, "firstName": vet.first_name, "lastName": vet.last_name,
        "specialties": [{"id": specialty.id, "name": specialty.name} for specialty in vet.specialties],
    } for vet in result.data.items] == _expected_vet_json()["vetList"]
    assert _canonical_state() == before
    response = client.get("/vets?page=1")
    assert response.status_code == 200
    assert response.mimetype == "application/json"
    assert response.get_json() == _expected_vet_json()
    assert _canonical_state() == before


def _expected_seed_state():
    return {
        "pet_types": (
            (1, "cat"), (2, "dog"), (3, "lizard"),
            (4, "snake"), (5, "bird"), (6, "hamster"),
        ),
        "specialties": ((1, "radiology"), (2, "surgery"), (3, "dentistry")),
        "vets": (
            (1, "James", "Carter"),
            (2, "Helen", "Leary"),
            (3, "Linda", "Douglas"),
            (4, "Rafael", "Ortega"),
            (5, "Henry", "Stevens"),
            (6, "Sharon", "Jenkins"),
        ),
        "vet_specialties": ((2, 1), (3, 2), (3, 3), (4, 2), (5, 1)),
        "owners": (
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
        ),
        "pets": (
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
        ),
        "visits": (
            (1, 7, "2013-01-01", "rabies shot"),
            (2, 8, "2013-01-02", "rabies shot"),
            (3, 8, "2013-01-03", "neutered"),
            (4, 7, "2013-01-04", "spayed"),
        ),
    }


def _case_18(client):
    first = _canonical_state()
    assert first == _expected_seed_state()
    assert {name: len(rows) for name, rows in first.items()} == {
        "pet_types": 6,
        "specialties": 3,
        "vets": 6,
        "vet_specialties": 5,
        "owners": 10,
        "pets": 13,
        "visits": 4,
    }
    reset_to_frozen_seed(db.session)
    assert _canonical_state() == first


def _case_19(client):
    before = _canonical_state()
    assert client.get_cookie("session") is None
    form = {
        "first_name": "Alice",
        "last_name": "Zephyr",
        "address": "1 Main St.",
        "city": "Madison",
        "telephone": "6085550000",
    }
    assert "csrf_token" not in form
    response = client.post("/owners/new", data=form)
    assert response.status_code == 302
    assert response.headers["Location"] == "/owners/11"
    assert "Cookie" not in response.request.headers
    assert "Authorization" not in response.request.headers
    owner = db.session.get(Owner, 11)
    assert owner is not None
    assert (
        owner.id,
        owner.first_name,
        owner.last_name,
        owner.address,
        owner.city,
        owner.telephone,
    ) == (11, "Alice", "Zephyr", "1 Main St.", "Madison", "6085550000")
    assert db.session.query(Owner).count() == 11
    _assert_one_row_change(before, "owners", (11, "Alice", "Zephyr", "1 Main St.", "Madison", "6085550000"))


def _case_20(client):
    before = _canonical_state()
    response = client.get("/owners/")
    assert response.status_code == 404
    assert _canonical_state() == before


CASE_RUNNERS = {
    "TC-01": _case_01,
    "TC-02": _case_02,
    "TC-03": _case_03,
    "TC-04": _case_04,
    "TC-05": _case_05,
    "TC-06": _case_06,
    "TC-07": _case_07,
    "TC-08": _case_08,
    "TC-09": _case_09,
    "TC-10": _case_10,
    "TC-11": _case_11,
    "TC-12": _case_12,
    "TC-13": _case_13,
    "TC-14": _case_14,
    "TC-15": _case_15,
    "TC-16": _case_16,
    "TC-17": _case_17,
    "TC-18": _case_18,
    "TC-19": _case_19,
    "TC-20": _case_20,
}


@pytest.mark.parametrize("case_id", CASE_IDS, ids=CASE_IDS)
def test_controlled_core_contract(case_id, contract_client):
    assert contract_client.application.config["CONTROLLED_C0_ENABLED"] is True
    assert contract_client.application.config["WTF_CSRF_ENABLED"] is False
    CASE_RUNNERS[case_id](contract_client)
