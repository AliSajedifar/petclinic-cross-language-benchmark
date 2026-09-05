from app.models import Specialty, Vet
from app.services.result import Page, ResultCategory, ServiceResult, SpecialtyView, VetView


PAGE_SIZE = 5


class VetService:
    def __init__(self, session):
        self._session = session

    def list_vets(self, page):
        if isinstance(page, bool) or not isinstance(page, int) or page < 1:
            return ServiceResult(ResultCategory.VALIDATION_ERROR, field="page")

        vets = self._session.query(Vet).order_by(Vet.last_name, Vet.first_name, Vet.id).all()
        total_items = len(vets)
        total_pages = (total_items + PAGE_SIZE - 1) // PAGE_SIZE
        start = (page - 1) * PAGE_SIZE
        views = []
        for vet in vets[start:start + PAGE_SIZE]:
            ordered_specialties = sorted(
                (specialty for specialty in vet.specialties if isinstance(specialty, Specialty)),
                key=lambda specialty: (specialty.name, specialty.id),
            )
            views.append(VetView(
                id=vet.id,
                first_name=vet.first_name,
                last_name=vet.last_name,
                specialties=tuple(
                    SpecialtyView(id=specialty.id, name=specialty.name)
                    for specialty in ordered_specialties
                ),
            ))
        data = Page(
            items=tuple(views),
            total_items=total_items,
            page=page,
            page_size=PAGE_SIZE,
            total_pages=total_pages,
        )
        return ServiceResult(ResultCategory.SUCCESS, data=data)
