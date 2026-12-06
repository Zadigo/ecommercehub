import pydantic


class ProductModel(pydantic.BaseModel):
    name: str = pydantic.Field(...)


class AllClothes(pydantic.BaseModel):
    allClothes: list[ProductModel] = pydantic.Field(...)
