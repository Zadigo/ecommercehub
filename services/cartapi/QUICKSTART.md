# Cart API - Quick Start Guide

## ✅ What's Been Created

Your new Django microservice **cartapi** has been successfully created with:

### Project Structure
```
services/cartapi/
├── cartapi/              # Main Django project folder
│   ├── __init__.py
│   ├── settings.py       # Django settings
│   ├── urls.py          # URL routing
│   ├── asgi.py          # ASGI configuration
│   └── wsgi.py          # WSGI configuration
├── manage.py            # Django management script
├── conftest.py          # Pytest configuration
├── pyproject.toml       # UV and dependency management
├── uv.lock              # Locked dependencies
├── README.md            # Project documentation
├── QUICKSTART.md        # This file
├── .vscode/
│   └── settings.json    # VS Code settings with Ruff formatting
└── .venv/              # Virtual environment (auto-created by uv)
```

### Installed Dependencies

**Development Tools:**
- pytest, pytest-django, pytest-timeout, pytest-aio, pytest-playwright, pytest-reportlog
- ruff (Python linter/formatter)

**Django & Web Framework:**
- Django 6.1
- Django REST Framework
- Daphne (ASGI server)
- Gunicorn (WSGI server)
- Whitenoise (static file serving)

**Database & Caching:**
- psycopg[binary,pool] (PostgreSQL)
- django-redis (Redis cache)

**Authentication & Authorization:**
- djangorestframework-simplejwt (JWT authentication)
- django-oauth-toolkit (OAuth2 support)
- django-axes (Brute-force protection)

**API & Documentation:**
- drf-spectacular (OpenAPI/Swagger docs)
- graphene-django (GraphQL support)

**Data & Storage:**
- boto3 (AWS S3 support)
- django-storages (Cloud storage)
- django-imagekit (Image processing)
- polars (Data processing)

**Task Queue:**
- huey (Task queue)

**Development Utilities:**
- django-debug-toolbar
- django-browser-reload
- django-watchfiles
- django-extensions
- factory-boy (Test fixtures)

**Additional Features:**
- django-cors-headers (CORS support)
- django-environ (Environment variables)
- django-filter (Filtering/search)
- django-import-export (Bulk import/export)
- stripe (Payment processing)
- twisted[http2,tls] (Advanced async support)
- unidecode (Unicode handling)

## 🚀 Getting Started

### 1. Navigate to the service
```bash
cd services/cartapi
```

### 2. Install dependencies
```bash
uv install
```
This installs all packages from `pyproject.toml` into the `.venv/` virtual environment.

### 3. Create a Django app
```bash
uv run python manage.py startapp myapp
```

### 4. Apply migrations
```bash
uv run python manage.py migrate
```

### 5. Run the development server
```bash
uv run python manage.py runserver
```
Server will be available at `http://localhost:8000`

### 6. Create a superuser
```bash
uv run python manage.py createsuperuser
```
Access the admin panel at `http://localhost:8000/admin/`

## 🧪 Testing

Run all tests with coverage:
```bash
uv run pytest
```

Run specific test file:
```bash
uv run pytest tests/test_views.py
```

Run specific test:
```bash
uv run pytest tests/test_views.py::TestCart::test_add_item
```

Watch mode (auto-rerun on file changes):
```bash
uv run pytest-watch
```

## 📝 Development Workflow

### Code Formatting
Ruff is configured to auto-format on save (see `.vscode/settings.json`).

Manually format:
```bash
uv run ruff format .
```

Check without formatting:
```bash
uv run ruff check .
```

### Environment Variables
Create a `.env` file in the project root:
```
DJANGO_DEBUG=True
DJANGO_SECRET_KEY=your-secret-key-here
DATABASE_URL=postgresql://user:password@localhost:5432/cartdb
REDIS_URL=redis://localhost:6379
```

Load with django-environ in settings.py:
```python
import environ

env = environ.Env()
environ.Env.read_env()

DEBUG = env('DJANGO_DEBUG', default=False)
```

## 🐳 Docker

The service is configured in `/docker-compose.yaml` with:
- **Container**: app_cartapi
- **Port**: 8000
- **Network**: ecommerce
- **Env file**: ./docker/environment/django.env
- **Volumes**: 
  - ./services/cartapi:/code
  - ./services/cartapi/media:/code/media:rw

### Build and run
```bash
cd /Volumes/Coding/Projects/Websites/ecommercehub
docker-compose up cartapi
```

## 📚 Documentation

- [Django Documentation](https://docs.djangoproject.com/)
- [Django REST Framework](https://www.django-rest-framework.org/)
- [drf-spectacular](https://drf-spectacular.readthedocs.io/)
- [Huey Task Queue](https://huey.readthedocs.io/)
- [Pytest-Django](https://pytest-django.readthedocs.io/)

## 💡 Next Steps

1. **Create apps** - Use `python manage.py startapp <app_name>` to create reusable Django apps
2. **Define models** - Create your data models in `models.py`
3. **Build APIs** - Use Django REST Framework to build API endpoints
4. **Write tests** - Add tests in a `tests/` folder
5. **Configure settings** - Update `cartapi/settings.py` for your needs
6. **Set up Traefix routing** - Update docker-compose.yaml labels with your domain

## ⚠️ Important Notes

- Always use `uv run` to execute Python commands
- Use `uv add <package>` to install new packages
- Never modify `.venv/` or `uv.lock` manually
- Keep `.env` files out of version control (add to `.gitignore`)

## 🤝 Integration with ecommercehub

This service is now part of the ecommercehub project:
- It's configured in the main `docker-compose.yaml`
- It uses the common ecommerce network
- It follows the project's protobuf-defined interfaces (see `/proto`)

Refer to the tagged proto file at `/proto/customerpurchase/v1/customerpurchase.proto` for data contracts.

---

Happy coding! 🎉
