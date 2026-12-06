from customerpurchase.v1 import customerpurchase_pb2_grpc

from shopapi.rpc.services import CustomerPurchaseService


def grpc_handlers(server):
    customerpurchase_pb2_grpc.add_PurchaseServiceServicer_to_server(
        CustomerPurchaseService.as_servicer(), server
    )
