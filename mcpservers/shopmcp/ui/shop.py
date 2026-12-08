import httpx2
import models
from fastmcp import FastMCPApp
from prefab_ui.app import PrefabApp
from prefab_ui.components import (
    Badge,
    Card,
    CardContent,
    Column,
    ForEach,
    Grid,
    Row,
    Text,
)
from prefab_ui.components.charts import BarChart, ChartSeries
from utils import SHOPAPI_CLIENT

project_ui_app = FastMCPApp("Notes")


@project_ui_app.ui
async def display_all_products() -> PrefabApp:
    query = "query { allClothes { id name } }"

    async with httpx2.AsyncClient() as client:
        response = await client.post(
            SHOPAPI_CLIENT,
            json={"query": query},
        )
        response.raise_for_status()
        products = models.GraphqlResponse[models.AllClothes](**response.json())

    with (
        PrefabApp(
            state={"products": [p.model_dump() for p in products.data.allClothes]}
        ) as app,
        Column(gap=4, css_class="p-6"),
        Grid(columns=[6, 6], gap=4),
    ):
        with (
            Card(),
            CardContent(),
            ForEach("products") as product,
            Row(gap=2, align="center"),
        ):
            Text(product.name, css_class="font-semibold")
            Badge(product.id)

        with Card(), CardContent():
            BarChart(
                data=[{"price": 1}],
                series=[
                    ChartSeries(data_key="price", label="Price"),
                ],
                x_axis="price",
                show_legend=True,
            )

    return app
