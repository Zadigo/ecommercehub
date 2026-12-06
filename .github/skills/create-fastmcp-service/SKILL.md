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

### Step 2.1: Create main folders

If the project's main top folder does not exist, create it then follow these steps:

1. Create an `__init__.py` file at the root
2. Create an `app.py` file and copy the contents of [/resources/template-app.txt](./resources/template-app.txt) into it
3. Create a `tests` folder at the root and in within the test folder create an `__init__.py` file
4. Create a `models` and a `workspace`  folder at the root
5. Create a `components` folder at the root
   1. Within the components folder create three folders: `tools`, `prompts` and `resources`
6. Create an `ui` folder at the root and add an `example.py` file into it with the content in [/resources/template-ui-app.txt](./resources/template-ui-app.txt)
7. Create a utils folder at the root and add the content from [/resources/template-utils.txt](./resources/template-utils.txt) into it
8. Use the template [/resources/template-readme.md](./resources/template-readme.md) to create the project README file.
   1. Replace `(Project Description)` with a default desription
   2. Replace `(Project Production Observations)` with observations related to the framework production obligations
   3. You can add additional useful observations in the `Notes` of the readme in regards to the framework that was used to create the project
9. Add a `.gitignore` file at the root with all the basic files or folder structures to ignore when pushing to git
10. Add a `fastmcp.json` file at the root of the project with the content of [/resources/template-fastmcp.json](./resources/template-fastmcp.json)

### Step 2.2: Install uv and dependencies

```Shell
uv init --bare

uv add factory-boy faker pytest pytest-timeout pytest-aio pytest-reportlog pytest-playwright pytest-env pytest-cov ruff --dev
```

### Step 2.3. Create other required files

1. Create `<project-path>/.vscode` code folder and copy the content of [/resources/template-settings.json](./resources/template-settings.json) into it.
2. Create `conftest.py` file in the project root and copy the content from [/resources/template-confest.txt](./resources/template-conftest.txt) into it
3. Create `<project-path>/metrics.py` file and copy the contents of [/resources/template-metrics.txt](./resources/template-metrics.txt) into it
4. Run `uv` to install the main required packages in [/resources/django-packages.json](./resources/fastmcp-packages.json)

<!-- ## Step 3: Update infrastructure

After creating the service, update the docker-compose.yaml using the update-infrastructure skill. -->

# Notes

Remember to replace all instances of `examplemcp` in the content that is copied to files

Remember to always use uv for running any python commands
