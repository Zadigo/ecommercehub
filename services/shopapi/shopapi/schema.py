import graphene
from shop.graphql.query import ClotheQuery


class Query(ClotheQuery, graphene.ObjectType):
    pass


schema = graphene.Schema(query=Query)
