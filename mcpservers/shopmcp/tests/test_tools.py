import pytest
from components.tools import shop
from models import AllClothes


@pytest.mark.e2e
async def test_get_all_products():
    result = await shop.get_all_products()
    assert result is not None
    assert isinstance(result, AllClothes)
