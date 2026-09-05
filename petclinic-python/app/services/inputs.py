from dataclasses import dataclass
from typing import Any, Mapping


@dataclass(frozen=True)
class OwnerInput:
    first_name: Any
    last_name: Any
    address: Any
    city: Any
    telephone: Any


@dataclass(frozen=True)
class PetInput:
    name: Any
    birth_date: Any
    pet_type_id: Any


@dataclass(frozen=True)
class VisitInput:
    date: Any
    description: Any


def _value(source, snake_name, canonical_name):
    if isinstance(source, Mapping):
        if canonical_name in source:
            return source[canonical_name]
        return source.get(snake_name)
    return getattr(source, snake_name, None)


def owner_values(source):
    return {
        "first_name": _value(source, "first_name", "firstName"),
        "last_name": _value(source, "last_name", "lastName"),
        "address": _value(source, "address", "address"),
        "city": _value(source, "city", "city"),
        "telephone": _value(source, "telephone", "telephone"),
    }


def pet_values(source):
    return {
        "name": _value(source, "name", "name"),
        "birth_date": _value(source, "birth_date", "birthDate"),
        "pet_type_id": _value(source, "pet_type_id", "petTypeId"),
    }


def visit_values(source):
    return {
        "date": _value(source, "date", "date"),
        "description": _value(source, "description", "description"),
    }
