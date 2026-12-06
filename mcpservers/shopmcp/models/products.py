import pydantic


class ProductModel(pydantic.BaseModel):
    name: str = pydantic.Field(...)
