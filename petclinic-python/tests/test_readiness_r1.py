"""Supplementary regressions; the twenty frozen TC identities remain unchanged."""

import pytest

from app.extensions import db
from app.services.owner_service import OwnerService
from app.services.pet_service import PetService
from test_contract_v1 import (
    _assert_one_row_change,
    _assert_success,
    _canonical_state,
    _expected_seed_state,
    _owner_row,
    _pet_row,
)


def _fresh_state(client):
    assert client.application.config["CONTROLLED_C0_ENABLED"] is True
    assert client.application.config["WTF_CSRF_ENABLED"] is False
    before = _canonical_state()
    assert before == _expected_seed_state()
    return before


def test_r01_returns_actual_created_pet(contract_client):
    before = _fresh_state(contract_client)
    result = PetService(db.session).create_pet(4, {
        "name": "\u0131ggy", "birthDate": "2020-01-01", "petTypeId": 1,
    })
    _assert_success(result)
    expected = (14, 4, "\u0131ggy", "2020-01-01", 1)
    assert _pet_row(result.data) == expected
    _assert_one_row_change(before, "pets", expected)


@pytest.mark.parametrize("transport", ["service", "http"])
def test_r02_padded_pet_create(transport, contract_client):
    before = _fresh_state(contract_client)
    padded = " " * 15 + "Nova" + " " * 15
    expected = (14, 1, "Nova", "2020-01-01", 1)
    if transport == "service":
        result = PetService(db.session).create_pet(1, {
            "name": padded, "birthDate": "2020-01-01", "petTypeId": 1,
        })
        _assert_success(result)
        assert _pet_row(result.data) == expected
    else:
        response = contract_client.post("/owners/1/pets/new", data={
            "name": padded, "birth_date": "2020-01-01", "type_id": "1",
        })
        assert response.status_code == 302
        assert response.headers["Location"] == "/owners/1"
    _assert_one_row_change(before, "pets", expected)


@pytest.mark.parametrize("transport", ["service", "http"])
def test_r02_padded_pet_update(transport, contract_client):
    before = _fresh_state(contract_client)
    padded = " " * 15 + "Nova" + " " * 15
    expected = (1, 1, "Nova", "2020-01-01", 1)
    if transport == "service":
        result = PetService(db.session).update_pet(1, 1, {
            "name": padded, "birthDate": "2020-01-01", "petTypeId": 1,
        })
        _assert_success(result)
        assert _pet_row(result.data) == expected
    else:
        response = contract_client.post("/owners/1/pets/1/edit", data={
            "name": padded, "birth_date": "2020-01-01", "type_id": "1",
        })
        assert response.status_code == 302
        assert response.headers["Location"] == "/owners/1"
    _assert_one_row_change(before, "pets", expected)


@pytest.mark.parametrize("transport", ["service", "http"])
def test_r02_padded_owner_create(transport, contract_client):
    before = _fresh_state(contract_client)
    padded = " " * 15 + "Alice" + " " * 15
    expected = (11, "Alice", "Zephyr", "1 Main St.", "Madison", "6085550000")
    if transport == "service":
        result = OwnerService(db.session).create_owner({
            "firstName": padded, "lastName": "Zephyr", "address": "1 Main St.",
            "city": "Madison", "telephone": "6085550000",
        })
        _assert_success(result)
        assert _owner_row(result.data) == expected
    else:
        response = contract_client.post("/owners/new", data={
            "first_name": padded, "last_name": "Zephyr", "address": "1 Main St.",
            "city": "Madison", "telephone": "6085550000",
        })
        assert response.status_code == 302
        assert response.headers["Location"] == "/owners/11"
    _assert_one_row_change(before, "owners", expected)


@pytest.mark.parametrize("transport", ["service", "http"])
def test_r02_padded_owner_update(transport, contract_client):
    before = _fresh_state(contract_client)
    padded = " " * 15 + "Alice" + " " * 15
    expected = (1, "Alice", "Zephyr", "1 Main St.", "Madison", "6085550000")
    if transport == "service":
        result = OwnerService(db.session).update_owner(1, {
            "firstName": padded, "lastName": "Zephyr", "address": "1 Main St.",
            "city": "Madison", "telephone": "6085550000",
        })
        _assert_success(result)
        assert _owner_row(result.data) == expected
    else:
        response = contract_client.post("/owners/1/edit", data={
            "first_name": padded, "last_name": "Zephyr", "address": "1 Main St.",
            "city": "Madison", "telephone": "6085550000",
        })
        assert response.status_code == 302
        assert response.headers["Location"] == "/owners/1"
    _assert_one_row_change(before, "owners", expected)
