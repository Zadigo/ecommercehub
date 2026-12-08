# Agents

This file provides guidance to AI coding agents when working with code in this repository.

## Overview

Ecommerce Hub is a backend monorepo that implements various micro-services that any frontend application can use to run tasks such as payments, product storage and retrieval, reviews storage and retrieval.

# Structure

*Explains the overall structure of the monorepo*

```
.
├── AGENTS.md
├── buf.gen.yaml
├── buf.yaml
├── docker
├── docker-compose.yaml
├── frontends
├── gen
│   ├── customerpurchase
│   ├── go.mod
│   ├── go.sum
│   └── minimalpurchase
├── go.work
├── go.work.sum
├── infrastructure
├── postman
│   ├── collections
│   ├── documents
│   ├── environments
│   ├── flows
│   ├── globals
│   ├── mocks
│   └── specs
├── proto
│   └── customerpurchase
├── service.schema.json
└── services
    ├── cartapi
    ├── paymentrouter
    ├── shopapi
    └── stripeapi
```

**Frontends**

Contains all frontend projects (e.g. Nuxt)

**Services**

Contains all the backend micro-services (e.g. Golang, Django)

**Proto**

Is the main folder for protocole buffer files that are used by micro-services that implement GrPC communication

**Infastructure**

Implements the files (Docker, Kubernetes) for hosting the services on different providers (e.g. EC2, GCP)

# Architecture

[The main architecture markdown file](./docs/main-architecture.md) explains the whole architecture of the project. The [mini architecture file](./docs/mini-architecture.md) gives a condensed overview of the global architecture of the project.

# Commands

## Setup

Read the *#commands* section of each project README file to understand how to setup each project individually.

## Production

```Shell
terraform init

terraform validate
```

```Shell

ansible-playbook example.yaml
```

### With Docker

### With Kubernetes

# References

*References to all the microservices README files that implement localized commands for each project*

* [Cart API](services/cartapi/README.md)
* [Payment Router](services/paymentrouter/README.md)
* [Shop API](services/shopapi/README.md)
* [Stripe API](services/stripeapi/README.md)
