from collections.abc import Sequence

from fastmcp.prompts import Message, prompt


@prompt
async def create_new_product_product(
    name: str, price: float, variants: Sequence[str] = ()
):
    prompt = f"""
    Create a new product in the database with the
    name {name} and a price of {price}.
    """

    if variants:
        prompt += f"""
        The product will have {len(variants)} which are {", ".join(variants)}.
        The variants will have the same price a the main product for now
        """

    prompt += """
    - Ensure that the product is not active when created
    - Ensure that the product price is greater than 1
    """

    return [
        Message(prompt),
        Message("I'll help you create the product.", role="assistant"),
    ]


@prompt
async def search_products(
    name: str,
    order_by: str | None = None,
    price_min: float | None = None,
    price_max: float | None = None,
    start_date: str | None = None,
    end_date: str | None = None,
):
    """Use this prompt to find products in the database that match the
    given criteria

    Arguments:
        name (str): Name to search for
        order_by (str | None): How to order results
        price_min (float | None): Minimum price
        price_max (float | None): Maximum price
        start_date (datetime.date | None): Start of date range e.g. 1/12/2026
        end_date (datetime.date | None): End of date range e.g. 1/12/2026
    """
    prompt = f"""Find products in the database containing the name '{name}'. Order the
    products by {order_by or "NAME"}."""

    if bool(start_date) and bool(end_date):
        prompt += f" Only return products that were created between {start_date} and {end_date}."

    if bool(start_date) and not bool(end_date):
        prompt += f" Only return the products that were created from the {start_date}."

    if not bool(start_date) and bool(end_date):
        prompt += f" Only return products that were created before the {end_date}."

    if bool(price_min) and bool(price_max):
        prompt += (
            f" Only return products with a price between {price_min} and {price_max}."
        )

    if bool(price_min) and not bool(price_max):
        prompt += f" Only return products with a price above {price_min}."

    if not bool(price_min) and bool(price_max):
        prompt += f" Only return products with a price below {price_max}."

    return [
        Message(prompt),
        Message("I'll help you get the products.", role="assistant"),
    ]
