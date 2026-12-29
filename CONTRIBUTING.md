# Contributing

Issues and ideas are welcome.

We do not take pull requests from outside Ribotic yet: we first need a contributor
license agreement. This page will say so when it is there.

    go vet ./...
    go test ./...
    golangci-lint run

When `go.mod` changes, run `go generate ./...`: it collects the licenses that go into the
programs again.
