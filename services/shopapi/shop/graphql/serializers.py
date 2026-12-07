from typing import Any

from rest_framework import fields, serializers

from shop.models import Clothe


class ClotheSerializer(serializers.Serializer):
    name = fields.CharField()

    def create(self, validated_data: dict[str, Any]):
        return Clothe.objects.create(**validated_data)

    def update(self, instance, validated_data):
        instance.name = validated_data.get("name", instance.name)
        instance.save()
        return instance
