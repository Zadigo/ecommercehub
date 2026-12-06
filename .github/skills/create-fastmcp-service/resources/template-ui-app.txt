from fastmcp import FastMCPApp
from prefab_ui.app import PrefabApp
from prefab_ui.components import (
    Card,
    CardContent,
    Column,
    Grid,
)
from prefab_ui.components.charts import BarChart, ChartSeries

project_ui_app = FastMCPApp("Notes")


@project_ui_app.ui
async def simple_app_view() -> PrefabApp:
    with (
        PrefabApp() as app,
        Column(gap=4, css_class="p-6"),
        Grid(columns=[1, 2], gap=4),
        Card(),
        CardContent(),
    ):
        BarChart(
            data={},
            series=[
                ChartSeries(dataKey="price", label="Price"),
            ],
            xAxis="price",
            showLegend=True,
        )
