from rest_framework import fields, serializers


class ClotheSerializer(serializers.Serializer):
    name = fields.CharField()
