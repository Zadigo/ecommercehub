import string
from collections.abc import Sequence

import httpx2
import metrics
import models
from fastmcp.tools import tool

TEMPLATE = "query { $key { $fields } }"


async def get_unpaginated_products(
    key: str, fields: str
) -> models.GraphqlResponse[models.AllClothes]:
    query = string.Template(TEMPLATE).substitute(key=key, fields=fields)

    async with httpx2.AsyncClient() as client:
        response = await client.post(
            "http://localhost:8000/graphql/",
            json={"query": query},
        )
        return models.GraphqlResponse[models.AllClothes](**response.json())


@tool
@metrics.REQUEST_TIME.time()
async def get_all_products() -> models.AllClothes:
    products = await get_unpaginated_products("allClothes", "id name")
    return products.data


@tool
@metrics.REQUEST_TIME.time()
async def get_product(name: str) -> Sequence[models.ProductModel]:
    return [models.ProductModel(name="Some name")]


@tool
@metrics.REQUEST_TIME.time()
async def create_new_product(name: str) -> Sequence[models.ProductModel]:
    return [models.ProductModel(name="Some name")]


@tool
@metrics.REQUEST_TIME.time()
async def modify_existing_product(name: str) -> Sequence[models.ProductModel]:
    return [models.ProductModel(name="Some name")]


@tool
@metrics.REQUEST_TIME.time()
async def delete_product(product_id: str) -> Sequence[models.ProductModel]:
    return [models.ProductModel(name="Some name")]
