from graphene_django import DjangoObjectType

from shop.models import Clothe


class ClotheType(DjangoObjectType):
    class Meta:
        model = Clothe
        fields = ("id", "name")
