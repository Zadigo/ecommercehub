import base64
import json
import logging
import pathlib
import sys

import httpx2
import redis
from turboenv.main import TurboEnv

BASE_DIR = pathlib.Path(__file__).parent.absolute()

WORKSPACE_DIR = BASE_DIR / "workspace"

environ = TurboEnv()
environ.load_envs(".env")

logging.basicConfig(level=logging.INFO, stream=sys.stderr)

logger = logging.getLogger("shopmcp")


SHOPAPI_CLIENT = environ.string("SHOPAPI_CLIENT")


def get_redis():
    redis_url = environ.string("REDIS", default="redis://localhost:6379/0")
    client = redis.from_url(redis_url)

    try:
        client.ping()
    except redis.ConnectionError:
        raise RuntimeError(f"Could not connect to Redis at {redis_url}")

    return client


def get_base64_credential():
    client_id = environ.string("CLIENT_ID")
    secret = environ.string("CLIENT_SECRET")
    credential = f"{client_id}:{secret}"

    return base64.b64encode(credential.encode("utf-8"))


async def login():
    async with httpx2.AsyncClient() as client:
        credentials = get_base64_credential()
        response = await client.post(
            environ.url("CLIENT_TOKEN_URL"),
            headers={
                "Authorization": f"Basic {credentials.decode()}",
                "Content-Type": "application/x-www-form-urlencoded",
            },
            data={
                "grant_type": "client_credentials",
            },
        )

        db = get_redis()
        if response.status_code == 200:
            json_credentials = response.json()
            db.set(
                "shopapi:token",
                json.dumps(json_credentials),
                ex=json_credentials["expires_in"],
            )


async def get_access_token():
    db = get_redis()
    result = db.get("shopapi:token")
    if result is not None:
        return json.loads(result)["access_token"]
    raise RuntimeError("No access token found")
