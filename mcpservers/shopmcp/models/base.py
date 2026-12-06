import pydantic


class GraphqlResponse[T](pydantic.BaseModel):
    data: T = pydantic.Field(...)
