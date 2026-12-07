import graphene

# from shop.graphql.mutation import ClotheMutation
from shop.graphql.query import ClotheQuery


class Mutation(graphene.ObjectType):
    # create_clothe = ClotheMutation.Field()
    pass


class Query(ClotheQuery, graphene.ObjectType):
    pass


schema = graphene.Schema(query=Query, mutation=Mutation)
