import graphene
from graphene_django.rest_framework.mutation import SerializerMutation

from shop.graphql.serializers import ClotheSerializer
from shop.graphql.types import ClotheType

# class ClotheMutation(graphene.Mutation):
#     class Arguments:
#         name = graphene.String(required=True)

#     clothe = graphene.Field(ClotheType)

#     @classmethod
#     def mutate(cls, root, info, name):
#         clothe = Clothe(name=name)
#         clothe.save()
#         return ClotheMutation(clothe=clothe)


class ClotheMutation(SerializerMutation):
    clothe = graphene.Field(ClotheType)

    class Meta:
        serializer_class = ClotheSerializer
        model_operations = ("create", "update")
        lookup_field = "id"
