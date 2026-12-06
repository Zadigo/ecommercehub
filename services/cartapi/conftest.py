import pathlib
import uuid

from django.conf import settings

BASE_DIR = pathlib.Path(__file__).parent.absolute()


def pytest_configure(config):
    if not settings.configured:
        settings.configure(
            BASE_DIR=BASE_DIR,
            SECRET_KEY=str(uuid.uuid4()),
            DEBUG=True,
            INSTALLED_APPS=[
                "django.contrib.admin",
                "django.contrib.auth",
                "django.contrib.contenttypes",
                "django.contrib.sessions",
                "django.contrib.messages",
                "django.contrib.staticfiles",
                "django_prometheus",
            ],
            DATABASES={
                "default": {
                    "ENGINE": "django.db.backends.sqlite3",
                    "NAME": BASE_DIR / "db.sqlite3",
                }
            },
            PROMETHEUS_METRIC_NAMESPACE="project",
        )
