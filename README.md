# go-libs

Shared internal helpers used across go-* libraries and application modules.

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

- `cryptox/rsax` — RSA PKCS#1 / PKCS#8
- `errgroup` (deprecated, use `golang.org/x/sync/errgroup`) — errgroup with panic recovery and an optional worker pool (adapted from golang.org/x/sync, BSD-3-Clause; see `errgroup/LICENSE`)
- `random` — CSPRNG helpers (`UUID`, `UUIDWithLen`, `MustToken`, `NumCode`)
- `types` — generic `Set` and slice/map utilities
- `timex` — JSON/database time type
- `jsonmap` — JSON map column type (database/sql; usable with GORM)
- `reflectx` — struct-to-map reflection (honours `json:"name,omitempty"`)
- `hash` — SHA-256 and HMAC-SHA256
- `lifecycle` — graceful shutdown: drain servers, then close dependencies within separate deadlines
- `archtest` — import layering rules checked from a module's tests
- `ratelimit` — token bucket, per-key buckets with bounded memory, fixed window shared through Redis

## License

MIT — see [LICENSE](LICENSE).
