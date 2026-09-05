from sqlalchemy import func

from app.clock import fixed_utc_clock
from app.models import Owner, Pet, Visit
from app.services.inputs import visit_values
from app.services.result import ResultCategory, ServiceResult
from app.services.validation import parse_contract_date, trim_required_text, utc_current_date


class VisitService:
    def __init__(self, session, clock=fixed_utc_clock):
        self._session = session
        self._clock = clock

    def create_visit(self, owner_id, pet_id, input_data):
        membership = self._get_owned_pet(owner_id, pet_id)
        if membership.category is ResultCategory.NOT_FOUND:
            return membership

        raw = visit_values(input_data)
        visit_date = parse_contract_date(raw["date"])
        if visit_date is None or visit_date <= utc_current_date(self._clock):
            return ServiceResult(ResultCategory.VALIDATION_ERROR, field="date")
        description = trim_required_text(raw["description"])
        if description is None:
            return ServiceResult(ResultCategory.VALIDATION_ERROR, field="description")

        pet = membership.data[1]
        next_id = (self._session.query(func.max(Visit.id)).scalar() or 0) + 1
        visit = Visit(id=next_id, visit_date=visit_date, description=description, pet=pet)
        self._session.add(visit)
        self._session.commit()
        return ServiceResult(ResultCategory.SUCCESS, data=visit)

    def _get_owned_pet(self, owner_id, pet_id):
        owner = self._session.get(Owner, owner_id)
        if owner is None:
            return ServiceResult(ResultCategory.NOT_FOUND)
        pet = self._session.query(Pet).filter(Pet.id == pet_id, Pet.owner_id == owner.id).one_or_none()
        if pet is None:
            return ServiceResult(ResultCategory.NOT_FOUND)
        return ServiceResult(ResultCategory.SUCCESS, data=(owner, pet))
