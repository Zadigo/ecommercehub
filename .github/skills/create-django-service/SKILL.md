---
name: create-django-service
description: Use when the the user wants to create a new Django micro-service or when the context of the conversation implies the creation of a new Django micro-service
---
# Overview

# Workflow

## Step 1: Go to the services folder

Check your current location. If your current path does not include `/ecommercehub/services` you need to navigate to this location.

**IMPORTANT:** DO NOT run any commands if you are not explicitly in the `/ecommercehub/services` folder.

## Step 2: Create the Django project

If no name is provided, ask the user for the name of the service.

**IMPORTANT:** The name should end with `api`. If not, take the user provided name and add `api` at the end. For example, `orders` becomes `ordersapi`.

```Shell
django-admin startproject <insert-name-here>
```

### Step 2.1: Install uv and dependencies

```Shell
uv init --bare

uv add django-browser-reload django-debug-toolbar django-watchfiles factory-boy faker pytest pytest-django pytest-timeout pytest-aio pytest-reportlog pytest-playwright pytest-env pytest-cov ruff --dev
```

### Step 2.2. Create subfolders

1. Create `<project-path>/.vscode` code folder and copy the content of [/resources/template-settings.json](./resources/template-settings.json) into it
2. Create `conftest.py` file in the project root and copy the content from [/resources/template-confest.txt](./resources/template-conftest.txt)
3. Create `<project-path>/<project-name>/metrics.py` file and copy the contents of [/resources/template-metrics.txt](./resources/template-metrics.txt)
4. Run `uv` to install the packages in [/resources/django-packages.json](./resources/django-packages.json)
5. Finalize the project with `python manage.py migrate`

<!-- 4. Add these packages in INSTALLED_APPS: corsheaders, drf_spectacular, debug_toolbar, import_export, storages, django_celery_beat, django_filters, rest_framework, rest_framework.authtoken, graphene_django, oauth2_provider, oauth_dcr, -->

<!-- 5. Update the MIDDLEWARE with "corsheaders.middleware.CorsMiddleware" and "debug_toolbar.middleware.DebugToolbarMiddleware" ensuring that middleware order is correct -->

<!-- 6. Copy the values of [/resources/other-settings.txt](./resources/other-settings.txt) -->

## Step 3: Update infrastructure

After creating the service, update the docker-compose.yaml using the update-infrastructure skill.

# Notes

Remember to always use uv for running Django commands.

For example:

```Shell
uv run python manage.py runserver
```
