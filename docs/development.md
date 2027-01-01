# Development guide

## Set up

You need the version of [Go](https://go.dev/dl/) in `go.mod`, or any later one.

```sh
go mod download
```

## Checks

| Command | What it does |
| --- | --- |
| `go test ./...` | Tests |
| `go vet ./...` | Suspicious code |
| `golangci-lint run` | Lint and format, with [golangci-lint](https://golangci-lint.run/) 2 |

Before opening a pull request, run them all:

```sh
go vet ./... && go test ./... && golangci-lint run
```

## Layout

| Path | What it is |
| --- | --- |
| `myproject.go` | The public package, at the root, so the import path is the repository |
| `myproject_test.go` | Tests from outside the package, and the example that pkg.go.dev shows |

## Releases

Maintainers do not edit versions by hand. After each merge, [Release Please](https://github.com/googleapis/release-please) updates a release pull request with the next version and the [changelog](../CHANGELOG.md), from the titles of the merged pull requests. Merging that pull request creates the tag and the GitHub release.

GitHub does not start CI by itself on a pull request opened by a workflow. When the release pull request asks for it, review the changes and choose **Approve workflows to run**.

The tag is the release: `go get` and pkg.go.dev read it from GitHub.
