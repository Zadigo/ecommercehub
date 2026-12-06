import pytest


@pytest.mark.django_db
def test_can_create_clothe(clothe_fixtures):
    assert len(clothe_fixtures) > 0
