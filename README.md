# go-testing-lab

Use table tests and fuzz seeds to check a page range.

## Run and test

Use a clean checkout. CI runs the same commands.

```sh
go test -race ./...
```

## Example

Run `go run .` to see page three of 23 items at ten per page return [20,23). Try `go test -fuzz=FuzzRange -fuzztime=10s` for random inputs. The invariant is that a valid slice stays ordered and within the collection.

## Limitations

One-based pages with a maximum size of 100. Pages past the end return an empty range. Concurrent dataset changes require a stable snapshot.

[Contribute](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT](LICENSE)
