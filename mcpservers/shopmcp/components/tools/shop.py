from collections.abc import Sequence

import metrics
from fastmcp.tools import tool
from models import products


@tool
@metrics.REQUEST_TIME.time()
async def get_all_products() -> Sequence[products.ProductModel]:
    return [products.ProductModel(name="Some name")]
