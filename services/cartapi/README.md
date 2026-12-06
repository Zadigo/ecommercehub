# Cart API Service

A Django-based microservice for managing shopping cart operations.

## Setup

1. Install dependencies:
   ```bash
   cd services/cartapi
   uv install
   ```

2. Run migrations:
   ```bash
   uv run python manage.py migrate
   ```

3. Run the development server:
   ```bash
   uv run python manage.py runserver
   ```

## Testing

Run tests with:
```bash
uv run pytest
```

## Configuration

- **Framework**: Django 6.1
- **API**: Django REST Framework
- **Task Queue**: Huey
- **Cache**: Redis
- **Database**: PostgreSQL (with psycopg)
- **Authentication**: JWT (djangorestframework-simplejwt)

## Development

- Use `uv run` to execute Python commands
- Code formatting: Ruff (automatically on save)
- Testing: pytest with coverage reports

## Contributing

Follow the project's coding standards as configured in `.vscode/settings.json`.
