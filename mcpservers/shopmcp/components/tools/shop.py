import string
from collections.abc import Sequence

import httpx2
import metrics
import models
from fastmcp.tools import tool

TEMPLATE = "query { $key { $fields } }"

CREATE_TEMPLATE = "mutation($input: $mutationInput!) { createClothe(input: $input) { $key { $fields } errors { field messages } } }"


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
async def search_all_products(
    name: str, order_by: str | None = None, ascending: bool = True
) -> models.GraphqlResponse[models.SearchProducts]:
    """
    Use this tool tp search for products in the database. Products can
    be searched by name.

    Arguments:
        name (str): Name to search for
        order_by (str | None): Field to order by
        ascending (bool): Sort order
    """
    template = "query($name: String!, $orderBy: OrderbyEnum!, $ascending: Boolean!) { searchProducts(name: $name, orderBy: $orderBy, ascending: $ascending) { id name } }"

    variables = {"name": name, "ascending": ascending}

    if order_by is None:
        variables["orderBy"] = "NAME"
    else:
        variables["orderBy"] = order_by.upper()

    async with httpx2.AsyncClient() as client:
        response = await client.post(
            "http://localhost:8000/graphql/",
            json={"query": template, "variables": variables},
        )
        return models.GraphqlResponse[models.SearchProducts](**response.json())


@tool
@metrics.REQUEST_TIME.time()
async def get_product(name: str) -> Sequence[models.ProductModel]:
    return [models.ProductModel(name="Some name")]


# @tool
# @metrics.REQUEST_TIME.time()
# async def create_new_product(name: str) -> models.GraphqlResponse[models.CreateClothe]:
#     template = "mutation($input: ClotheMutationInput!) { createClothe(input: $input) { clothe { id name } errors { field messages } } }"

#     async with httpx2.AsyncClient() as client:
#         response = await client.post(
#             "http://localhost:8000/graphql/",
#             json={"query": template, "variables": {"input": {"name": name}}},
#         )
#         return models.GraphqlResponse[models.CreateClothe](**response.json())


@tool
@metrics.REQUEST_TIME.time()
async def modify_existing_product(name: str) -> Sequence[models.ProductModel]:
    return [models.ProductModel(name="Some name")]


@tool
@metrics.REQUEST_TIME.time()
async def delete_product(product_id: str) -> Sequence[models.ProductModel]:
    return [models.ProductModel(name="Some name")]


@tool
@metrics.REQUEST_TIME.time()
async def get_average_product_prices() -> Sequence[models.ProductModel]:
    return [models.ProductModel(name="Some name")]


@tool
@metrics.REQUEST_TIME.time()
async def get_product_price_statistics() -> Sequence[models.ProductModel]:
    return [models.ProductModel(name="Some name")]
