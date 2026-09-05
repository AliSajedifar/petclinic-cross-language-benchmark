from dataclasses import dataclass
from enum import Enum
from typing import Any, Optional, Tuple


class ResultCategory(str, Enum):
    SUCCESS = "SUCCESS"
    NOT_FOUND = "NOT_FOUND"
    VALIDATION_ERROR = "VALIDATION_ERROR"
    CONFLICT = "CONFLICT"


@dataclass(frozen=True)
class Page:
    items: Tuple[Any, ...]
    total_items: int
    page: int
    page_size: int
    total_pages: int


@dataclass(frozen=True)
class ServiceResult:
    category: ResultCategory
    data: Any = None
    field: Optional[str] = None


@dataclass(frozen=True)
class SpecialtyView:
    id: int
    name: str


@dataclass(frozen=True)
class VetView:
    id: int
    first_name: str
    last_name: str
    specialties: Tuple[SpecialtyView, ...]

    @property
    def full_name(self):
        return f"{self.first_name} {self.last_name}"

    def get_nr_of_specialties(self):
        return len(self.specialties)
