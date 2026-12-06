from django_grpc_framework.services import Service

from shopapi.rpc.serializers import CreatePurchaseSerializer, GetCustomerInfoSerializer


class CustomerPurchaseService(Service):
    def CreatePurchase(self, request, context):
        # posts = Post.objects.all()
        serializer = CreatePurchaseSerializer([], many=True)
        yield from serializer.message

    def GetCustomerInfo(self, request, context):
        # posts = Post.objects.all()
        serializer = GetCustomerInfoSerializer([], many=True)
        yield from serializer.message
