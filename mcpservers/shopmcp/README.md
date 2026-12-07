# Shop MCP

**(Project Description)**

# Core flow

> [!NOTE] ✏️ Quick overview the internal project flow
> Illustrates the internal project logic flow for the shop MCP server

# Commands

## Setup

```Shell
uv sync # Install runtime + dev + tests dependencies

fastmcp run app.py --transport http --port 8001 # Run MCP HTTP transport

fastmcp run # Run STDIO transport

fastmcp dev apps app.py # Run Fastmcp apps locally

npx @modelcontextprotocol/inspector /path/to/ecommercehub/mcpservers/shopmcp/app.py:mcp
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

## Production

(Project Production Observations)

## Notes
