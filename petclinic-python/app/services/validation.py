import re
from datetime import date, datetime, timezone


ASCII_WHITESPACE = " \t\n\r\f\v"
ASCII_UPPER = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
ASCII_LOWER = "abcdefghijklmnopqrstuvwxyz"
ASCII_FOLD_TABLE = str.maketrans(ASCII_UPPER, ASCII_LOWER)


def trim_required_text(value):
    if not isinstance(value, str):
        return None
    normalized = value.strip(ASCII_WHITESPACE)
    return normalized if normalized else None


def is_exact_phone(value):
    return isinstance(value, str) and re.fullmatch(r"[0-9]{10}", value) is not None


def ascii_fold(value):
    return value.translate(ASCII_FOLD_TABLE)


def parse_contract_date(value):
    if isinstance(value, datetime):
        return None
    if isinstance(value, date):
        return value
    if not isinstance(value, str) or re.fullmatch(r"[0-9]{4}-[0-9]{2}-[0-9]{2}", value) is None:
        return None
    try:
        return date.fromisoformat(value)
    except ValueError:
        return None


def parse_positive_integer(value):
    if isinstance(value, bool):
        return None
    if isinstance(value, int):
        return value if value > 0 else None
    if isinstance(value, str) and re.fullmatch(r"[0-9]+", value):
        parsed = int(value)
        return parsed if parsed > 0 else None
    return None


def utc_current_date(clock):
    instant = clock()
    if isinstance(instant, datetime):
        if instant.tzinfo is None:
            return instant.date()
        return instant.astimezone(timezone.utc).date()
    if isinstance(instant, date):
        return instant
    raise TypeError("clock must return a date or datetime")
