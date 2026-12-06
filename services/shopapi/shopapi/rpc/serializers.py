from django_grpc_framework import proto_serializers
from rest_framework.fields import CharField


class CreatePurchaseSerializer(proto_serializers.ProtoSerializer):
    pass


class GetCustomerInfoSerializer(proto_serializers.ProtoSerializer):
    name = CharField()
