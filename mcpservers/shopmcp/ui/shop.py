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
    Separator,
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
        products = models.GraphqlResponse[models.AllClothes](**response.json())

    with (
        PrefabApp(),
        Column(gap=4, css_class="p-6") as view,
        Grid(columns=[1, 12], gap=4),
        Card(),
        CardContent(),
    ):
        with ForEach("notes") as note, Row(gap=2, align="center"):
            Text(note.name, css_class="font-semibold")
            Badge(note.id)

        Separator()

    with PrefabApp(), Card(), CardContent():
        BarChart(
            data=[{"price": 1}],
            series=[
                ChartSeries(dataKey="price", label="Price"),
            ],
            xAxis="price",
            showLegend=True,
        )

    return PrefabApp(view=view, state={"products": products.data.allClothes})
