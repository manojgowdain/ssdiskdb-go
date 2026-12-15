# Contributing

Thank you for helping. Issues and pull requests are welcome.

## Before you open a pull request

```bash
gofmt -l .            # prints nothing
go vet ./...
go test -race ./...
```

The integration tests need a running SSDiskDB server and **delete everything
in the namespace** of the address you give them, so use a server ID of its own:

```bash
npx @manojgowdain/ssdiskdb server add go-test go-test-key --path ./test-db
npx @manojgowdain/ssdiskdb start --path ./test-db
SSDISKDB_TEST_URL='ssdiskdb://go-test-key@localhost:8971/go-test' go test -race ./...
```

## Guidelines

- No dependencies outside the standard library.
- Every call takes a `context.Context` first and is safe for concurrent use.
- Name methods after the server's operations, and document what they return
  when a key is missing.
- Never repeat a write automatically: a write whose result is unknown returns a
  `*ConnectionError` with `OutcomeUnknown` set.
- Add a test for every change, and a line to `CHANGELOG.md`.

Problems with the server itself belong in
[manojgowdain/ssdiskdb](https://github.com/manojgowdain/ssdiskdb/issues).

## Releases

Maintainers tag `vX.Y.Z` on `main` after CI passes, then request the version
from the Go module proxy (`GOPROXY=https://proxy.golang.org go list -m github.com/manojgowdain/ssdiskdb-go@vX.Y.Z`).
A published version can never be changed: fix mistakes with a new version.
