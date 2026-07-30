# tmp-test-repo

A deliberately tiny Go program used as a test target. It has a `calc` package
with a few pure functions (`Sum`, `Max`, `Mean`) and a `main.go` that prints
their results for a fixed slice of numbers.

Standard library only — no third-party dependencies.

## Commands

```sh
go build ./...
go test ./...
```
