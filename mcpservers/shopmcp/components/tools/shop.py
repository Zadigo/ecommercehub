from collections.abc import Sequence

import metrics
from fastmcp.tools import tool
from models import products


@tool
@metrics.REQUEST_TIME.time()
async def get_all_products() -> Sequence[products.ProductModel]:
    return [products.ProductModel(name="Some name")]


@tool
@metrics.REQUEST_TIME.time()
async def get_product(name: str) -> Sequence[products.ProductModel]:
    return [products.ProductModel(name="Some name")]


@tool
@metrics.REQUEST_TIME.time()
async def create_new_product(name: str) -> Sequence[products.ProductModel]:
    return [products.ProductModel(name="Some name")]


@tool
@metrics.REQUEST_TIME.time()
async def modify_existing_product(name: str) -> Sequence[products.ProductModel]:
    return [products.ProductModel(name="Some name")]


@tool
@metrics.REQUEST_TIME.time()
async def delete_product(product_id: str) -> Sequence[products.ProductModel]:
    return [products.ProductModel(name="Some name")]
