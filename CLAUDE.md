# go-libs AI development context

> Single source of truth. `AGENTS.md` is a symlink to this file.
> This repository is self-contained: every rule that binds a change to it is in
> this file, in [CONTRIBUTING.md](CONTRIBUTING.md) and in [doc.go](doc.go). The
> monorepo this library is developed in holds a wider authoring standard and a
> module index, but neither is published here and nothing here depends on them.

## Scope

- Standalone module `github.com/andywang2011/go-libs`: **a collection of small cross-library utilities** — pure functions, no network clients.
- Depends on no other go-*. Consumers: go-app-kit and every demo-*.

## Commands

```bash
go build ./... && go test ./...
go doc ./hash   # query per subpackage
```

## Subpackage map

| Subpackage | Capability | Red line |
|---|---|---|
| `hash` | SHA-256 / HMAC-SHA256 | Never add an MD5 or SHA-1 public API for integrity use |
| `cryptox/rsax` | Legacy RSA helpers only (PEM/base64 parsing, PKCS1v15/PSS, chunked OAEP); new code uses go-crypto | Signing and encryption refuse keys under 2048 bits; ECB, DES and CBC are forbidden |
| `errgroup` | errgroup with panic recovery and an optional worker pool (derived from x/sync, BSD-3) | Single use; keep `errgroup/LICENSE` |
| `random` | CSPRNG tokens and UUIDs | Must use `crypto/rand`; returns an error rather than panicking |
| `timex` | JSON-friendly time types | The serialisation format is a contract |
| `types` / `jsonmap` / `reflectx` | Collection, map and reflection helpers | Pure functions, stateless |
| `lifecycle` | Graceful shutdown for several servers, closer registration (LIFO, `errors.Join`), `CloseBounded` | Signals and Exit are injectable; never `log.Fatal` |
| `archtest` | Package-import layering checks for use in tests (`DefaultServiceRules` is an optional preset) | Reads source only, never executes it |
| `ratelimit` | `Bucket`, `Keyed` (in-process, bounded memory), `Window` (fixed window shared through a `Counter`; use `NewScriptCounter` for Redis) | Independent of any HTTP framework; a store error is returned as is, and the caller decides to allow or deny |

## Design constraints (doc.go is the source of truth)

- Small, framework-agnostic utilities. **No network clients** — that is each SDK library's job. No dependency on gin or any other HTTP framework. Standard library only.
- Key and token generation always uses a CSPRNG; errors are returned as `error`.
- Multi-package library: the README lists each subpackage as a one-line link, and the API documentation lives in each subpackage's `doc.go`.

## Rules for changing this library

- A change to an exported function's signature or behaviour is breaking → CHANGELOG plus a major version (every demo-* depends on this library).
- A new cryptographic primitive must meet the secure defaults (AES-GCM, `crypto/rand`, SHA-256 or better). A forbidden primitive kept for third-party protocol compatibility must stay **unexported**.
- A behaviour change → CHANGELOG, then ask the maintainer to tag. Do not touch the application side's `go.mod` and do not add a `replace`.
- Tests: table-driven per subpackage, plus edges. Keep `doc_test.go` runnable.

## Document index

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · [CONTRIBUTING.md](CONTRIBUTING.md)
