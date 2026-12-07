import pydantic


class ProductModel(pydantic.BaseModel):
    name: str | None = pydantic.Field(default=None)


class AllClothes(pydantic.BaseModel):
    allClothes: list[ProductModel] = pydantic.Field(...)


class SearchProducts(pydantic.BaseModel):
    searchProducts: list[ProductModel] = pydantic.Field(...)


class _CreatedProductModel(pydantic.BaseModel):
    clothe: ProductModel | None = pydantic.Field(default=None)


class CreateClothe(pydantic.BaseModel):
    createClothe: _CreatedProductModel = pydantic.Field(...)
    errors: dict | None = pydantic.Field(default=None)
