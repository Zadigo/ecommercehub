import json

from graphene_django.utils.testing import GraphQLTestCase


class TestShopGraphql(GraphQLTestCase):
    GRAPHQL_URL = "/graphql/"

    def test_some_query(self):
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
