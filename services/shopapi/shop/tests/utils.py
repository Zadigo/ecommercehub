import random

import faker
from factory import LazyAttribute
from factory.django import DjangoModelFactory

from shop.models import Clothe

NAMES = [
    "Mini-jupe à paillettes",
    "Jupe midi rustique",
    "Minijupe à volants",
    "Jupe midi à entre-deux",
    "Minijupe taille croisée",
    "Minijupe en dentelle volants",
    "Jupe midi en satin",
    "Short en jean taille haute",
    "Short en jean taille basse",
    "Short en jean déchiré",
    "Short en jean à revers",
    "Short en jean à poches",
    "Short en jean à boutons",
    "Short en jean à taille élastique",
    "Short en jean à taille haute et poches",
]

dynamic_names = faker.providers.DynamicProvider("names", elements=NAMES)


class FactoryClothe(DjangoModelFactory):
    class Meta:
        model = Clothe
        django_get_or_create = ("name",)

    name = LazyAttribute(lambda _: random.choice(NAMES))
