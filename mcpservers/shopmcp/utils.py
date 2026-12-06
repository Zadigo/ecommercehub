import logging
import pathlib
import sys

import redis
from turboenv.main import TurboEnv

BASE_DIR = pathlib.Path(__file__).parent.absolute()

WORKSPACE_DIR = BASE_DIR / "workspace"

environ = TurboEnv()
environ.load_envs(".env")

logging.basicConfig(level=logging.INFO, stream=sys.stderr)

logger = logging.getLogger("shopmcp")


def get_redis():
    redis_url = environ.string("REDIS", default="redis://localhost:6379/0")
    client = redis.from_url(redis_url)

    try:
        client.ping()
    except redis.ConnectionError:
        raise RuntimeError(f"Could not connect to Redis at {redis_url}")

    return client
