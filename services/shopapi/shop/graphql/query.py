import graphene
from graphene.types import ResolveInfo
from graphene_django import DjangoObjectType

from shop.models import Clothe


class CategoryType(DjangoObjectType):
    class Meta:
        model = Clothe
        fields = ("id", "name")


class ClotheQuery(graphene.ObjectType):
    all_clothes = graphene.List(CategoryType)
    clothe_by_name = graphene.Field(CategoryType, name=graphene.String(required=True))

    def resolve_all_clothes(root, info: ResolveInfo):
        return Clothe.objects.all()

    def resolve_clothe_by_name(root, info: ResolveInfo, name: str):
        try:
            return Clothe.objects.get(name=name)
        except Clothe.DoesNotExist:
            return None
