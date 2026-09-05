from pathlib import Path
from tempfile import TemporaryDirectory

import pytest
from app import create_app
from app.config import ControlledC0Config, TestConfig
from app.extensions import db
from app.models import PetType
from seed import reset_to_frozen_seed


@pytest.fixture
def app():
    app = create_app(TestConfig)
    with app.app_context():
        db.create_all()
        db.session.add(PetType(name="dog"))
        db.session.add(PetType(name="cat"))
        db.session.commit()
        yield app
        db.session.remove()
        db.drop_all()


@pytest.fixture
def client(app):
    return app.test_client()


@pytest.fixture
def sqlite_tmp_path():
    with TemporaryDirectory(prefix="petclinic-", dir=Path(__file__).parent) as directory:
        yield Path(directory)


@pytest.fixture
def contract_app(sqlite_tmp_path):
    database_path = (sqlite_tmp_path / "controlled-c0.db").as_posix()

    class ContractC0Config(ControlledC0Config):
        TESTING = True
        SECRET_KEY = "controlled-c0-test-secret"
        SQLALCHEMY_DATABASE_URI = f"sqlite:///{database_path}"

    contract_app = create_app(ContractC0Config)
    with contract_app.app_context():
        db.create_all()
        reset_to_frozen_seed(db.session)
        yield contract_app
        db.session.remove()
        db.drop_all()
        db.engine.dispose()


@pytest.fixture
def contract_client(contract_app):
    return contract_app.test_client()
