# go-libs

Shared internal helpers used across go-* libraries and application modules.

## Install

```bash
go get github.com/andywang2011/go-libs@v0.1.0
```

## Quick start

```go
digest := hash.SHA256Hex("hello")
fmt.Println(digest)
```

## Examples

- `cryptox/aesx` — AES-CBC with explicit IV (legacy data only)
- `cryptox/rsax` — RSA PKCS#1 / PKCS#8
- `random` — CSPRNG helpers (`UUID`, `UUIDWithLen`, `MustToken`, `NumCode`)
- `types` — generic `Set` and slice/map utilities
- `timex` — JSON/database time type
- `jsonmap` — GORM JSON map column type
- `reflectx` — struct-to-map reflection (honours `json:"name,omitempty"`)
- `hash` — SHA-256 and HMAC-SHA256

```bash
cd go-libs/examples/sha256 && go run .
```

## License

MIT — see [LICENSE](LICENSE).
