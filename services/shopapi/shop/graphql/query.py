import graphene
from graphene.types import ResolveInfo

from shop.graphql.types import ClotheType
from shop.models import Clothe


class ClotheQuery(graphene.ObjectType):
    all_clothes = graphene.List(ClotheType)
    clothe_by_name = graphene.Field(ClotheType, name=graphene.String(required=True))

    def resolve_all_clothes(root, info: ResolveInfo):
        return Clothe.objects.all()

    def resolve_clothe_by_name(root, info: ResolveInfo, name: str):
        try:
            return Clothe.objects.get(name=name)
        except Clothe.DoesNotExist:
            return None
