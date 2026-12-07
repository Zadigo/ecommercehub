import json

from graphene_django.utils.testing import GraphQLTestCase


class TestShopGraphql(GraphQLTestCase):
    GRAPHQL_URL = "/graphql/"

    def test_get_all_products(self):
        response = self.query(
            """
            query {
                allClothes {
                    id
                    name
                }
            }
            """,
        )

        content = json.loads(response.content)
        self.assertResponseNoErrors(response)

    def test_search_products(self):
        response = self.query(
            """
            query($name: String!, $orderBy: OrderbyEnum) {
                searchProducts(name: $name, orderBy: $orderBy) {
                    id
                    name
                }
            }
            """,
            variables={"name": "shirt", "orderBy": "NAME"},
        )

        content = json.loads(response.content)
        self.assertResponseNoErrors(response)
