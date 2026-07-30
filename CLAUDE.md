# tmp-test-repo

Tiny Go module: a `calc` package of pure functions plus a `main.go` that prints
their results.

## Build and test

```sh
go build ./...
go test ./...
gofmt -l .
```

All three must pass; `gofmt -l .` must print nothing.

## Rules

- Standard library only. Do not add third-party dependencies.
- Keep new code in the `calc` package, with table-driven tests alongside it.
