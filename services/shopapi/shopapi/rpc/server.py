from modernrpc.server import Protocol, RpcServer

server = RpcServer(supported_protocol=Protocol.JSON_RPC)


@server.register_procedure
def add(a: int, b: int) -> int:
    """Add two numbers and return the result.

    :param a: First number
    :param b: Second number
    :return: Sum of a and b
    """
    return a + b
