from flask import Blueprint, abort, current_app, flash, redirect, render_template, request, url_for

from app.extensions import db
from app.forms import OwnerForm, PetForm, VisitForm
from app.models import PetType
from app.services.inputs import OwnerInput, PetInput, VisitInput
from app.services.owner_service import OwnerService
from app.services.pet_service import PetService
from app.services.result import ResultCategory
from app.services.visit_service import VisitService


owners_bp = Blueprint("owners", __name__, url_prefix="/owners")


def _page_argument():
    raw_page = request.args.get("page", "1")
    try:
        return int(raw_page)
    except (TypeError, ValueError):
        return 0


def _clock():
    return current_app.config["C0_CLOCK"]


def _add_result_error(form, field, message):
    names = {
        "firstName": "first_name",
        "lastName": "last_name",
        "birthDate": "birth_date",
        "petTypeId": "type_id",
        "date": "visit_date",
    }
    form_field = getattr(form, names.get(field, field), None)
    if form_field is not None:
        form_field.errors = [message]


def _pet_type_choices():
    return [
        (pet_type.id, pet_type.name)
        for pet_type in PetType.query.order_by(PetType.name, PetType.id).all()
    ]


@owners_bp.route("/find")
def find():
    return render_template("owners/find.html")


@owners_bp.route("")
def list_owners():
    prefix = request.args.get("lastName", "")
    result = OwnerService(db.session).search_owners(prefix, _page_argument())
    if result.category is ResultCategory.VALIDATION_ERROR:
        abort(400)

    page = result.data
    if prefix and page.total_items == 0:
        flash("not found", "error")
        return render_template("owners/find.html")
    if prefix and page.total_items == 1:
        return redirect(url_for("owners.details", owner_id=page.items[0].id))
    return render_template(
        "owners/list.html",
        owners=page.items,
        current_page=page.page,
        total_pages=page.total_pages,
        total_items=page.total_items,
    )


@owners_bp.route("/new", methods=["GET", "POST"])
def new_owner():
    form = OwnerForm()
    if request.method == "POST":
        owner_input = OwnerInput(
            first_name=request.form.get("first_name"),
            last_name=request.form.get("last_name"),
            address=request.form.get("address"),
            city=request.form.get("city"),
            telephone=request.form.get("telephone"),
        )
        result = OwnerService(db.session).create_owner(owner_input)
        if result.category is ResultCategory.SUCCESS:
            flash("New Owner Created", "success")
            return redirect(url_for("owners.details", owner_id=result.data.id))
        _add_result_error(form, result.field, "invalid value")
        flash("There was an error in creating the owner.", "error")
    return render_template("owners/form.html", form=form, title="New Owner")


@owners_bp.route("/<int:owner_id>/edit", methods=["GET", "POST"])
def edit_owner(owner_id):
    service = OwnerService(db.session)
    if request.method == "POST":
        owner_input = OwnerInput(
            first_name=request.form.get("first_name"),
            last_name=request.form.get("last_name"),
            address=request.form.get("address"),
            city=request.form.get("city"),
            telephone=request.form.get("telephone"),
        )
        result = service.update_owner(owner_id, owner_input)
        if result.category is ResultCategory.NOT_FOUND:
            abort(404)
        form = OwnerForm()
        if result.category is ResultCategory.SUCCESS:
            flash("Owner Values Updated", "success")
            return redirect(url_for("owners.details", owner_id=result.data.id))
        _add_result_error(form, result.field, "invalid value")
        owner = service.get_owner(owner_id).data
        flash("There was an error in updating the owner.", "error")
        return render_template("owners/form.html", form=form, title="Edit Owner", owner=owner)

    result = service.get_owner(owner_id)
    if result.category is ResultCategory.NOT_FOUND:
        abort(404)
    return render_template(
        "owners/form.html",
        form=OwnerForm(obj=result.data),
        title="Edit Owner",
        owner=result.data,
    )


@owners_bp.route("/<int:owner_id>")
def details(owner_id):
    result = OwnerService(db.session).get_owner(owner_id)
    if result.category is ResultCategory.NOT_FOUND:
        abort(404)
    return render_template("owners/details.html", owner=result.data)


@owners_bp.route("/<int:owner_id>/pets/new", methods=["GET", "POST"])
def new_pet(owner_id):
    owner_result = OwnerService(db.session).get_owner(owner_id)
    if owner_result.category is ResultCategory.NOT_FOUND:
        abort(404)
    owner = owner_result.data
    form = PetForm()
    form.type_id.choices = _pet_type_choices()
    if request.method == "POST":
        pet_input = PetInput(
            name=request.form.get("name"),
            birth_date=request.form.get("birth_date"),
            pet_type_id=request.form.get("type_id"),
        )
        result = PetService(db.session, _clock()).create_pet(owner_id, pet_input)
        if result.category is ResultCategory.NOT_FOUND:
            abort(404)
        if result.category is ResultCategory.SUCCESS:
            flash("New Pet has been Added", "success")
            return redirect(url_for("owners.details", owner_id=owner.id))
        message = "already exists" if result.category is ResultCategory.CONFLICT else "invalid value"
        _add_result_error(form, result.field, message)
    return render_template("pets/form.html", form=form, owner=owner, title="New Pet")


@owners_bp.route("/<int:owner_id>/pets/<int:pet_id>/edit", methods=["GET", "POST"])
def edit_pet(owner_id, pet_id):
    service = PetService(db.session, _clock())
    if request.method == "POST":
        pet_input = PetInput(
            name=request.form.get("name"),
            birth_date=request.form.get("birth_date"),
            pet_type_id=request.form.get("type_id"),
        )
        result = service.update_pet(owner_id, pet_id, pet_input)
        if result.category is ResultCategory.NOT_FOUND:
            abort(404)
        if result.category is ResultCategory.SUCCESS:
            flash("Pet details has been edited", "success")
            return redirect(url_for("owners.details", owner_id=owner_id))
        membership = service._get_owned_pet(owner_id, pet_id)
        owner, pet = membership.data
        form = PetForm()
        form.type_id.choices = _pet_type_choices()
        message = "already exists" if result.category is ResultCategory.CONFLICT else "invalid value"
        _add_result_error(form, result.field, message)
        return render_template(
            "pets/form.html", form=form, owner=owner, pet=pet, title="Edit Pet"
        )

    membership = service._get_owned_pet(owner_id, pet_id)
    if membership.category is ResultCategory.NOT_FOUND:
        abort(404)
    owner, pet = membership.data
    form = PetForm(obj=pet)
    form.type_id.choices = _pet_type_choices()
    form.type_id.data = pet.type_id
    return render_template("pets/form.html", form=form, owner=owner, pet=pet, title="Edit Pet")


@owners_bp.route("/<int:owner_id>/pets/<int:pet_id>/visits/new", methods=["GET", "POST"])
def new_visit(owner_id, pet_id):
    service = VisitService(db.session, _clock())
    if request.method == "POST":
        visit_input = VisitInput(
            date=request.form.get("visit_date"),
            description=request.form.get("description"),
        )
        result = service.create_visit(owner_id, pet_id, visit_input)
        if result.category is ResultCategory.NOT_FOUND:
            abort(404)
        if result.category is ResultCategory.SUCCESS:
            flash("Your visit has been booked", "success")
            return redirect(url_for("owners.details", owner_id=owner_id))
        membership = service._get_owned_pet(owner_id, pet_id)
        owner, pet = membership.data
        form = VisitForm()
        _add_result_error(form, result.field, "invalid value")
        return render_template("visits/form.html", form=form, owner=owner, pet=pet)

    membership = service._get_owned_pet(owner_id, pet_id)
    if membership.category is ResultCategory.NOT_FOUND:
        abort(404)
    owner, pet = membership.data
    return render_template("visits/form.html", form=VisitForm(), owner=owner, pet=pet)
