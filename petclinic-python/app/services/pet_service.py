from sqlalchemy import func

from app.clock import fixed_utc_clock
from app.models import Owner, Pet, PetType
from app.services.inputs import pet_values
from app.services.result import ResultCategory, ServiceResult
from app.services.validation import (
    ascii_fold,
    parse_contract_date,
    parse_positive_integer,
    trim_required_text,
    utc_current_date,
)


class PetService:
    def __init__(self, session, clock=fixed_utc_clock):
        self._session = session
        self._clock = clock

    def create_pet(self, owner_id, input_data):
        owner = self._session.get(Owner, owner_id)
        if owner is None:
            return ServiceResult(ResultCategory.NOT_FOUND)

        values, pet_type, field = self._validated_values(input_data)
        if field is not None:
            return ServiceResult(ResultCategory.VALIDATION_ERROR, field=field)
        if self._has_duplicate(owner.id, values["name"], None):
            return ServiceResult(ResultCategory.CONFLICT, field="name")

        next_id = (self._session.query(func.max(Pet.id)).scalar() or 0) + 1
        pet = Pet(
            id=next_id,
            name=values["name"],
            birth_date=values["birth_date"],
            owner=owner,
            type=pet_type,
        )
        self._session.add(pet)
        self._session.commit()
        return ServiceResult(ResultCategory.SUCCESS, data=pet)

    def update_pet(self, owner_id, pet_id, input_data):
        owner = self._session.get(Owner, owner_id)
        if owner is None:
            return ServiceResult(ResultCategory.NOT_FOUND)
        pet = self._session.query(Pet).filter(Pet.id == pet_id, Pet.owner_id == owner.id).one_or_none()
        if pet is None:
            return ServiceResult(ResultCategory.NOT_FOUND)

        values, pet_type, field = self._validated_values(input_data)
        if field is not None:
            return ServiceResult(ResultCategory.VALIDATION_ERROR, field=field)
        if self._has_duplicate(owner.id, values["name"], pet.id):
            return ServiceResult(ResultCategory.CONFLICT, field="name")

        pet.name = values["name"]
        pet.birth_date = values["birth_date"]
        pet.type = pet_type
        self._session.commit()
        return ServiceResult(ResultCategory.SUCCESS, data=pet)

    def _get_owned_pet(self, owner_id, pet_id):
        owner = self._session.get(Owner, owner_id)
        if owner is None:
            return ServiceResult(ResultCategory.NOT_FOUND)
        pet = self._session.query(Pet).filter(Pet.id == pet_id, Pet.owner_id == owner.id).one_or_none()
        if pet is None:
            return ServiceResult(ResultCategory.NOT_FOUND)
        return ServiceResult(ResultCategory.SUCCESS, data=(owner, pet))

    def _validated_values(self, input_data):
        raw = pet_values(input_data)
        name = trim_required_text(raw["name"])
        if name is None:
            return None, None, "name"
        birth_date = parse_contract_date(raw["birth_date"])
        if birth_date is None or birth_date > utc_current_date(self._clock):
            return None, None, "birthDate"
        pet_type_id = parse_positive_integer(raw["pet_type_id"])
        pet_type = self._session.get(PetType, pet_type_id) if pet_type_id is not None else None
        if pet_type is None:
            return None, None, "petTypeId"
        return {"name": name, "birth_date": birth_date}, pet_type, None

    def _has_duplicate(self, owner_id, name, excluded_pet_id):
        folded_name = ascii_fold(name)
        pets = self._session.query(Pet).filter(Pet.owner_id == owner_id).all()
        return any(
            pet.id != excluded_pet_id and ascii_fold(pet.name) == folded_name
            for pet in pets
        )
