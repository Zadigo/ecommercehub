import pathlib

from django.conf import settings

BASE_DIR = pathlib.Path(__file__).parent.absolute()


def pytest_configure(config):
    if not settings.configured:
        settings.configure()
