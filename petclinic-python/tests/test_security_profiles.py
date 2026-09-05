from app import create_app
from app.config import Config
from app.extensions import db
from app.models import Owner
from seed import reset_to_frozen_seed


def test_default_profile_rejects_tokenless_owner_post(sqlite_tmp_path):
    database_path = (sqlite_tmp_path / "native-security.db").as_posix()

    class NativeSecurityTestConfig(Config):
        TESTING = True
        SECRET_KEY = "native-security-test-secret"
        SQLALCHEMY_DATABASE_URI = f"sqlite:///{database_path}"

    app = create_app(NativeSecurityTestConfig)
    with app.app_context():
        reset_to_frozen_seed(db.session)

    assert app.config["CONTROLLED_C0_ENABLED"] is False
    assert app.config["WTF_CSRF_ENABLED"] is True

    client = app.test_client()
    assert client.get_cookie("session") is None
    response = client.post("/owners/new", data={
        "first_name": "Alice",
        "last_name": "Zephyr",
        "address": "1 Main St.",
        "city": "Madison",
        "telephone": "6085550000",
    })

    assert response.status_code == 400
    with app.app_context():
        assert db.session.query(Owner).count() == 10
        assert db.session.get(Owner, 11) is None
        db.session.remove()
        db.drop_all()
        db.engine.dispose()
