import pathlib
import uuid

import pytest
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
                "oauth2_provider",
                "graphene_django",
                "shop",
            ],
            DATABASES={
                "default": {
                    "ENGINE": "django.db.backends.sqlite3",
                    "NAME": BASE_DIR / "db.sqlite3",
                }
            },
            PROMETHEUS_METRIC_NAMESPACE="project",
            ROOT_URLCONF="shopapi.urls",
            GRAPHENE={"SCHEMA": "shopapi.schema.schema"},
        )


@pytest.fixture
def clothe_fixtures():
    from shop.models import Clothe
    from shop.tests.utils import FactoryClothe

    items: list[Clothe] = FactoryClothe.build_batch(10)
    return items
