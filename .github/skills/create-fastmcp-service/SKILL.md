---
name: create-fastmcp-service
description: Use when the the user wants to create a mcp service or when the context of the conversation implies the creation of a new mcp service
---
# Overview

# Workflow

## Step 1: Go to the mcpservers folder

Check your current location. If your current path does not include `/ecommercehub/mcpservers` you need to navigate to this location.

**IMPORTANT:** DO NOT run any commands if you are not explicitly in the `/ecommercehub/mcpservers` folder.

## Step 2: Create the mcp project

If no name is provided, ask the user for the name of the service.

**IMPORTANT:** The name should end with `mcp`. If not, take the user provided name and add `mcp` at the end. For example, `orders` becomes `ordersmcp`.

### Step 2.1: Install uv and dependencies

```Shell
uv init --bare

uv add factory-boy faker pytest pytest-timeout pytest-aio pytest-reportlog pytest-playwright pytest-env ruff --dev
```

### Step 2.2. Create subfolders

1. Create `<project-path>/.vscode` code folder and copy the content of [/resources/template-settings.json](./resources/template-settings.json) into it.
2. Create the main folder using the name of the project
   1. Create an `__init__.py` file
   2. Create an `app.py` file and copy the contents of
   3. Create a `tests` folder at the root and in that folder create a `__init__.py`
3. Create `conftest.py` file in the project root and copy the content from [/resources/template-confest.txt](./resources/template-conftest.txt)
4. Create `<project-path>/<project-name>/metrics.py` file and copy the contents of [/resources/template-metrics.txt](./resources/template-metrics.txt)
5. Run `uv` to install the packages in [/resources/django-packages.json](./resources/fastmcp-packages.json)

<!-- ## Step 3: Update infrastructure

After creating the service, update the docker-compose.yaml using the update-infrastructure skill. -->

# Notes

Remember to replace all instances of `examplemcp` in the content that is copied to files

Remember to always use uv for running Django commands.
