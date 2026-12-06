---
name: update-infrastructure
description: Use this skill when the user wants to update the docker-compose.yaml file when a new micro-service is created
---
# Overview

This skill updates the docker-compose.yaml for new services. It handles service definitions, volumes, and networks.

# Workflow

## Step 1: Start file update

Using the template in [./resources/template-service.yaml](./resources/template-service.yaml), create the new service block and add (append) it to the docker-compose.yaml. Replace all instances of `exampleapi` with the name of the new service.

# Notes

Remember to only run these commands at the root the folder and **ONLY** for the `docker-compose.yaml` file located in it. Running these commands on anything else, abort immediately and ask the user what exactly he wants to do next.
