import os
from flask import Flask, render_template

from app.config import Config
from app.extensions import db, csrf


def create_app(config_class=Config):
    app = Flask(__name__)
    app.config.from_object(config_class)

    # ensure the sqlite data dir exists (mirrors H2 file DB behaviour)
    if app.config["SQLALCHEMY_DATABASE_URI"].startswith("sqlite:///") and \
            not app.config["SQLALCHEMY_DATABASE_URI"].endswith(":memory:"):
        db_path = app.config["SQLALCHEMY_DATABASE_URI"].replace("sqlite:///", "")
        os.makedirs(os.path.dirname(db_path), exist_ok=True)

    db.init_app(app)
    csrf.init_app(app)

    from app.routes.main import main_bp
    from app.routes.owners import owners_bp
    from app.routes.vets import vets_bp

    app.register_blueprint(main_bp)
    app.register_blueprint(owners_bp)
    app.register_blueprint(vets_bp)

    @app.errorhandler(404)
    def not_found(e):
        return render_template("error.html", message="The resource was not found."), 404

    @app.errorhandler(500)
    def server_error(e):
        return render_template("error.html", message="Something went wrong."), 500

    with app.app_context():
        db.create_all()

    return app
