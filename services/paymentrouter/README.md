# Payment Router

This is a Go service scaffold; it does not yet expose an API or route payments.

Run from this directory:

```Shell
go run .
go test ./...
```

## Generate protocol buffer files

Install [Buf](https://buf.build/docs/installation/) and configure the
repository's Buf module and generation templates before running these commands
from the repository root. The `gen` directory is expected to contain the
generated Go code.

```Shell
buf lint
buf generate

cd gen
go mod init paymentrouter/gen
go mod tidy
cd ..

go work init ./gen ./services/paymentrouter ./services/stripeapi
```

Add other Go service modules to the workspace as needed.

# Architecture

*Global architecture from the router to the payment micro-services*

```mermaid
flowchart LR

H(Request) --> |http|R(Router)
R --> E(Event)
E <--> |grpc|M(Stripe)
E <--> |grpc|K(Klarna)
R --> |grpc| D(Django)
D --> P(Postgres)
```

**Sequences**

```mermaid
sequenceDiagram

autonumber

participant R as Router
participant E as StripeApi
participant S@{ type: "boundary" } as Stripe
participant D@{ type: "entity" } as Django
participant P@{ type: "database" } as Postgres

R ->> E: create event
E --> D: Coupons/Reductions
D --> E: Coupons/Reductions Response
E ->> S: notify Stripe
S ->> E: Stripe Response
E ->> R: notify result
E ->> D: notify Django
D ->> P: update Postgres
```
