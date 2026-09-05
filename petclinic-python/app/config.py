import os

from app.clock import fixed_utc_clock

BASE_DIR = os.path.abspath(os.path.dirname(os.path.dirname(__file__)))


class Config:
    """Base configuration (mirrors Spring PetClinic's application.properties)."""
    SECRET_KEY = os.environ.get("SECRET_KEY", "petclinic-dev-secret-key")
    SQLALCHEMY_DATABASE_URI = os.environ.get(
        "DATABASE_URL", f"sqlite:///{os.path.join(BASE_DIR, 'data', 'petclinic.db')}"
    )
    SQLALCHEMY_TRACK_MODIFICATIONS = False
    WTF_CSRF_ENABLED = True
    CONTROLLED_C0_ENABLED = False
    C0_CLOCK = fixed_utc_clock


class ControlledC0Config(Config):
    """Explicit startup-only profile for the controlled C0 runtime."""

    CONTROLLED_C0_ENABLED = True
    WTF_CSRF_ENABLED = False


class TestConfig(ControlledC0Config):
    TESTING = True
    SQLALCHEMY_DATABASE_URI = "sqlite:///:memory:"
