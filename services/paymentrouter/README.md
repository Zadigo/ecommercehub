# Payment Router

This is a Go service scaffold; it does not yet expose an API or route payments.

Run from this directory:

```sh
go run .
go test ./...
```

## Generate protocol buffer files

Install [Buf](https://buf.build/docs/installation/) and configure the
repository's Buf module and generation templates before running these commands
from the repository root. The `gen` directory is expected to contain the
generated Go code.

```sh
buf lint
buf generate

cd gen
go mod init paymentrouter/gen
go mod tidy
cd ..

go work init ./gen ./services/paymentrouter ./services/stripeapi
```

Add other Go service modules to the workspace as needed.
