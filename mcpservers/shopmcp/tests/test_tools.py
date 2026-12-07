import pytest
from components.tools import shop
from models import AllClothes


@pytest.mark.e2e
async def test_get_all_products():
    result = await shop.get_all_products()
    assert result is not None
    assert isinstance(result, AllClothes)


# @pytest.mark.e2e
# async def test_create_new_product():
#     result = await shop.create_new_product("Test")
#     assert result is not None
#     assert result.data.createClothe.clothe.name == "Test"
