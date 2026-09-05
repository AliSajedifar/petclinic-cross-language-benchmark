from flask_wtf import FlaskForm
from wtforms import StringField, DateField, SelectField, TextAreaField
from wtforms.validators import DataRequired, Length, Regexp, ValidationError

from app.clock import fixed_utc_clock


class OwnerForm(FlaskForm):
    first_name = StringField("First Name", validators=[DataRequired()])
    last_name = StringField("Last Name", validators=[DataRequired()])
    address = StringField("Address", validators=[DataRequired()])
    city = StringField("City", validators=[DataRequired()])
    telephone = StringField(
        "Telephone",
        validators=[
            DataRequired(),
            Regexp(r"^[0-9]{10}$", message="Telephone must be a 10-digit number"),
        ],
    )


def _birth_date_not_in_future(form, field):
    if field.data and field.data > fixed_utc_clock().date():
        raise ValidationError("Birth date cannot be in the future")


class PetForm(FlaskForm):
    name = StringField("Name", validators=[DataRequired()])
    birth_date = DateField("Birth Date", validators=[DataRequired(), _birth_date_not_in_future])
    type_id = SelectField("Type", coerce=int, validators=[DataRequired()])


def _visit_date_must_be_future(form, field):
    if field.data and field.data <= fixed_utc_clock().date():
        raise ValidationError("Visit date must be after today")


class VisitForm(FlaskForm):
    visit_date = DateField("Date", validators=[DataRequired(), _visit_date_must_be_future])
    description = TextAreaField(
        "Description", validators=[DataRequired(), Length(max=255)]
    )
