import graphene

from shop.graphql.types import ClotheType
from shop.models import Clothe


class ClotheMutation(graphene.Mutation):
    class Arguments:
        name = graphene.String(required=True)

    clothe = graphene.Field(ClotheType)

    @classmethod
    def mutate(cls, root, info, name):
        clothe = Clothe(name=name)
        clothe.save()
        return ClotheMutation(clothe=clothe)
