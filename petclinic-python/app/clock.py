from datetime import datetime, timezone


FROZEN_INSTANT = datetime(2026, 9, 4, 12, 0, 0, tzinfo=timezone.utc)


def fixed_utc_clock():
    return FROZEN_INSTANT
