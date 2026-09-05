from app.extensions import db
from app.models import Vet, Specialty


def test_vets_list_page(app, client):
    with app.app_context():
        vet = Vet(first_name="Helen", last_name="Leary")
        vet.specialties.append(Specialty(name="radiology"))
        db.session.add(vet)
        db.session.commit()

    resp = client.get("/vets.html")
    assert resp.status_code == 200
    assert b"Helen Leary" in resp.data
    assert b"radiology" in resp.data


def test_vets_json(app, client):
    with app.app_context():
        db.session.add(Vet(first_name="James", last_name="Carter"))
        db.session.commit()

    resp = client.get("/vets")
    assert resp.status_code == 200
    data = resp.get_json()
    assert any(v["lastName"] == "Carter" for v in data["vetList"])


def test_vets_pagination(app, client):
    with app.app_context():
        for i in range(7):
            db.session.add(Vet(first_name=f"Vet{i}", last_name=f"Last{i}"))
        db.session.commit()

    resp = client.get("/vets.html")
    assert resp.status_code == 200
    assert b"Page 1 of 2" in resp.data

    resp2 = client.get("/vets.html?page=2")
    assert resp2.status_code == 200
    assert b"Page 2 of 2" in resp2.data
