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


class ProductStatistics(pydantic.BaseModel):
    average_price: float = pydantic.Field(default=0)
    min_price: float = pydantic.Field(default=0)
    max_price: float = pydantic.Field(default=0)
    min_date: str = pydantic.Field(default="")
    max_date: str = pydantic.Field(default="")
    average_date: str = pydantic.Field(default="")
    count: int = pydantic.Field(default=0)
