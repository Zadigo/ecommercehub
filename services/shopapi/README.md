# Shop Api

Django service scaffold using SQLite for local development. No shop-specific models or endpoints have been added.

# Core flow

> [!NOTE] ✏️ Quick overview the internal project flow
> Illustrates the internal project logic flow for the shop API

# Commands

## Setup

```Shell
uv sync # Install runtime + dev + tests dependencies

uv run python manage.py migrate

uv run python manage.py runserver
```

## Tests

```Shell
uv run pytest -n auto                    # Full test suite (parallelized)

uv run pytest -n auto -k "jsonrpc"       # Filter by keyword

uv run pytest tests/test_e2e.py::TextExampleThing::test_example_test  # Single test

uv run pytest -n auto --cov --cov-report=term-missing                    # With coverage
```

## Linting and formatting

```Shell

uv run ruff check .           # Lint

uv run ruff check . --fix     # Lint with auto-fix

uv run ruff format .          # Format

uv run ruff format . --check  # Check formatting
```

## Generate protocol buffer code

**NOTE:** Replace relative paths of `proto_path` and `./customerpurchase/v1/customerpurchase.proto` with the fully qualifies path

```Shell

uv run python -m grpc_tools.protoc --proto_path=./proto --python_out=./ --grpc_python_out=./ ./customerpurchase/v1/customerpurchase.proto
```

## Production

From the repository root, `docker compose up --build shopapi` starts the
development server; run migrations with `docker compose run --rm shopapi uv run --no-sync python manage.py migrate`. The existing Traefik host
`example.com` is a placeholder and requires a separately configured proxy.

With debug enabled, an unset `DJANGO_SECRET_KEY` generates a temporary key on each start; set a persistent secret in the environment to preserve sessions. Debug is disabled by default outside Compose and requires `DJANGO_SECRET_KEY`. Configure `DJANGO_ALLOWED_HOSTS` as a comma-separated list when needed. The Compose configuration and Django development server are not for production.
