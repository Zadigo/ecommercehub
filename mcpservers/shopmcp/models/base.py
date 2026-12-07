import pydantic


class GraphqlResponse[T](pydantic.BaseModel):
    data: T = pydantic.Field(...)
    errors: list[str] = pydantic.Field(default_factory=list)
