# go-libs

Shared internal helpers used across go-* libraries and application modules.

[![Go Reference](https://pkg.go.dev/badge/github.com/andywang2011/go-libs.svg)](https://pkg.go.dev/github.com/andywang2011/go-libs)
[![test](https://github.com/andywang2011/go-libs/actions/workflows/test.yml/badge.svg)](https://github.com/andywang2011/go-libs/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## Install

```bash
go get github.com/andywang2011/go-libs@latest
```

## Quick start

```go
digest := hash.SHA256Hex("hello")
fmt.Println(digest)
```

## Examples

Runnable examples are the `Example*` functions in `example_test.go`; they compile and run with the test suite and render on [pkg.go.dev](https://pkg.go.dev/github.com/andywang2011/go-libs#pkg-examples).

## License

MIT — see [LICENSE](LICENSE).
