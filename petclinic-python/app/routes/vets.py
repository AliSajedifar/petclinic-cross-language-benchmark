from flask import Blueprint, abort, jsonify, render_template, request

from app.extensions import db
from app.services.result import ResultCategory
from app.services.vet_service import VetService


vets_bp = Blueprint("vets", __name__)


def _page_argument():
    raw_page = request.args.get("page", "1")
    try:
        return int(raw_page)
    except (TypeError, ValueError):
        return 0


def _vet_page():
    result = VetService(db.session).list_vets(_page_argument())
    if result.category is ResultCategory.VALIDATION_ERROR:
        abort(400)
    return result.data


@vets_bp.route("/vets.html")
def show_vet_list():
    page = _vet_page()
    return render_template(
        "vets/list.html",
        vets=page.items,
        current_page=page.page,
        total_pages=page.total_pages,
        total_items=page.total_items,
    )


@vets_bp.route("/vets")
def show_resources_vet_list():
    page = _vet_page()
    return jsonify({
        "vetList": [
            {
                "id": vet.id,
                "firstName": vet.first_name,
                "lastName": vet.last_name,
                "specialties": [
                    {"id": specialty.id, "name": specialty.name}
                    for specialty in vet.specialties
                ],
            }
            for vet in page.items
        ]
    })
