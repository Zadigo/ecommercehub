import graphene
from graphene.types import ResolveInfo

from shop.graphql.types import ClotheType
from shop.models import Clothe


class OrderbyEnum(graphene.Enum):
    NAME = "name"


class ClotheQuery(graphene.ObjectType):
    all_clothes = graphene.List(ClotheType)
    searchProducts = graphene.List(
        ClotheType,
        name=graphene.String(required=True),
        order_by=OrderbyEnum(),
        ascending=graphene.Boolean(),
    )

    def resolve_all_clothes(root, info: ResolveInfo):
        return Clothe.objects.all()

    def resolve_searchProducts(
        root, info: ResolveInfo, name: str, order_by: object | None = None, ascending: bool | None = None
    ):
        qs = Clothe.objects.filter(name__icontains=name)
        if order_by is None:
            return qs
        
        if ascending is False:
            return qs.order_by(f"-{order_by.value}")
        
        return qs.order_by(order_by.value)
