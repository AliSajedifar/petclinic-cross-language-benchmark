from sqlalchemy import func

from app.models import Owner
from app.services.inputs import owner_values
from app.services.result import Page, ResultCategory, ServiceResult
from app.services.validation import ascii_fold, is_exact_phone, trim_required_text


PAGE_SIZE = 5


class OwnerService:
    def __init__(self, session):
        self._session = session

    def search_owners(self, prefix, page):
        if not isinstance(prefix, str):
            return ServiceResult(ResultCategory.VALIDATION_ERROR, field="prefix")
        if isinstance(page, bool) or not isinstance(page, int) or page < 1:
            return ServiceResult(ResultCategory.VALIDATION_ERROR, field="page")

        folded_prefix = ascii_fold(prefix)
        owners = [
            owner
            for owner in self._session.query(Owner).all()
            if ascii_fold(owner.last_name).startswith(folded_prefix)
        ]
        owners.sort(key=lambda owner: (owner.last_name, owner.first_name, owner.id))
        total_items = len(owners)
        total_pages = (total_items + PAGE_SIZE - 1) // PAGE_SIZE
        start = (page - 1) * PAGE_SIZE
        data = Page(
            items=tuple(owners[start:start + PAGE_SIZE]),
            total_items=total_items,
            page=page,
            page_size=PAGE_SIZE,
            total_pages=total_pages,
        )
        return ServiceResult(ResultCategory.SUCCESS, data=data)

    def get_owner(self, owner_id):
        owner = self._session.get(Owner, owner_id)
        if owner is None:
            return ServiceResult(ResultCategory.NOT_FOUND)
        return ServiceResult(ResultCategory.SUCCESS, data=owner)

    def create_owner(self, input_data):
        values, field = self._validated_values(input_data)
        if field is not None:
            return ServiceResult(ResultCategory.VALIDATION_ERROR, field=field)

        next_id = (self._session.query(func.max(Owner.id)).scalar() or 0) + 1
        owner = Owner(id=next_id, **values)
        self._session.add(owner)
        self._session.commit()
        return ServiceResult(ResultCategory.SUCCESS, data=owner)

    def update_owner(self, owner_id, input_data):
        owner = self._session.get(Owner, owner_id)
        if owner is None:
            return ServiceResult(ResultCategory.NOT_FOUND)

        values, field = self._validated_values(input_data)
        if field is not None:
            return ServiceResult(ResultCategory.VALIDATION_ERROR, field=field)

        owner.first_name = values["first_name"]
        owner.last_name = values["last_name"]
        owner.address = values["address"]
        owner.city = values["city"]
        owner.telephone = values["telephone"]
        self._session.commit()
        return ServiceResult(ResultCategory.SUCCESS, data=owner)

    def _validated_values(self, input_data):
        raw = owner_values(input_data)
        values = {}
        for field_name in ("first_name", "last_name", "address", "city"):
            value = trim_required_text(raw[field_name])
            if value is None:
                canonical = {
                    "first_name": "firstName",
                    "last_name": "lastName",
                    "address": "address",
                    "city": "city",
                }[field_name]
                return None, canonical
            values[field_name] = value
        if not is_exact_phone(raw["telephone"]):
            return None, "telephone"
        values["telephone"] = raw["telephone"]
        return values, None
