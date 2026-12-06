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
        Message("I'll help you create the product.", role="assistant")
    ]
