from contextlib import asynccontextmanager

from fastmcp import FastMCP
from fastmcp.server.auth import JWTVerifier, MultiAuth, OAuthProxy
from fastmcp.server.middleware.caching import ResponseCachingMiddleware
from fastmcp.server.providers import FileSystemProvider
from fastmcp.skills.provider import SkillsDirectoryProvider
from key_value.aio.stores.redis import RedisStore
from ui.shop import project_ui_app
from utils import BASE_DIR, logger

upstream_verifier = JWTVerifier(
    jwks_uri="https://login.example.com/.well-known/jwks.json",
    issuer="http://localhost:8000",
    audience="shopmcp",
)

auth = MultiAuth(
    server=OAuthProxy(
        upstream_authorization_endpoint="http://localhost:8000/o/authorize",
        upstream_token_endpoint="http://localhost:8000/o/token",
        upstream_client_id="shopmcp",
        upstream_client_secret="secret",
        token_verifier=upstream_verifier,
        base_url="http://localhost:8000",
    ),
    verifiers=[
        JWTVerifier(
            jwks_uri="https://internal-issuer.example.com/.well-known/jwks.json",
            issuer="https://internal-issuer.example.com",
            audience="ecommercehub",
        ),
    ],
)

middleware = ResponseCachingMiddleware(
    cache_storage=RedisStore(host="localhost", port=6379)
)


INSTRUCTIONS: str = """"""


@asynccontextmanager
async def lifespan(app: FastMCP):
    try:
        yield
    except Exception:
        logger.critical(
            "An error occurred during the lifespan of the MCP server.", exc_info=True
        )
    finally:
        pass


mcp = FastMCP(
    name="SHOPMCP",
    instructions=INSTRUCTIONS,
    lifespan=lifespan,
    on_duplicate="ignore",
    strict_input_validation=False,
    providers=[
        project_ui_app,
        FileSystemProvider(BASE_DIR.joinpath("components"), reload=True),
        SkillsDirectoryProvider(roots=BASE_DIR.joinpath(".claude", "skills")),
        # FileUpload(
        #    title="Enrich Dataset",
        #    description="Upload files to enrich the dataset with INSEE data.",
        # ),
    ],
)
