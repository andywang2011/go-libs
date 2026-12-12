# Changelog


## [Unreleased]

## [0.4.1] - 2026-12-12

### Deprecated

- `errgroup` subpackage: use `golang.org/x/sync/errgroup`. It is a maintained fork with two additions (panic recovery, worker pool) and will be removed in the next major version.

## [0.4.0] - 2026-12-12

### Added

- `errgroup` subpackage, merged from the standalone go-errgroup repository (now deprecated). Import path: `github.com/andywang2011/go-libs/errgroup`.

### Removed (BREAKING)

- `libs.Doc()` (it only returned a placeholder string).
- `CODE_OF_CONDUCT.md`, `CONTRIBUTING.md` and the nested `examples/sha256` module.

### Changed

- `review_p2_test.go` renamed `dependency_policy_test.go`; the obsolete S-084 "forwards removed" test is gone.

### Changed

- The `go` directive is now 1.27.5 (fixes GO-2026-7038 and GO-2026-7052 in the standard library).

## [0.3.0] - 2026-12-11

### Removed (breaking)

- `cryptox/aesx` (AES-CBC without integrity). Use `go-crypto/aesgcm` (P2 B1).
- The GORM dependency. `JSONMap` keeps `Scan`/`Value`; `GormDataType` now returns `json`, and `GormDBDataType` is gone, so PostgreSQL columns need `gorm:"type:jsonb"` for jsonb (P2 B37).

### Removed

- S-084: **breaking** — the crypto forwards `encrypt`, `cryptox/pgp` and the `cryptox/aesx` GCM helpers are removed now (this replaces the earlier "no earlier than 2027-03-01" plan). Import `github.com/andywang2011/go-crypto` (`encrypt`, `pgp`, `aesgcm`); formats are unchanged. `go-libs` no longer depends on `go-crypto`.

### Fixed

- `rsax.ParsePKCS8PrivateKey` returns an error for a non-RSA key instead of panicking (SEC-009).
- **Breaking:** `timex.JSONTime` parses and formats as UTC instead of the host timezone (I18-003).

## [0.2.3] - 2026-11-30

### Deprecated

- `cryptox/aesx` AES-CBC (`CBCEncryptWithIV` / `CBCDecryptWithIV`) marked deprecated in godoc;
  migrate to `github.com/andywang2011/go-crypto`. CBC removal from go-libs is planned.

## [0.2.2] - 2026-11-29

### Changed

- `encrypt`, `cryptox/pgp`, and `cryptox/aesx` GCM helpers are deprecated forwards to `go-crypto`.
- Removed the temporary `replace => ../go-crypto` after pinning the published `github.com/andywang2011/go-crypto@v0.2.0`.
- `cryptox/aesx` CBC and `cryptox/rsax` remain local (Deprecated comments).


## [0.2.0] - 2026-11-07

### Breaking

- Removed `cryptox/aesx` ECB (`ECBEncrypt`, `ECBDecrypt`) and CBC with key-as-IV (`CBCEncrypt`, `CBCDecrypt`)
- Removed the `cryptox/ades` package (DES, 3DES, AES block modes)
- `aesx.PKCS7UnPadding` now returns `([]byte, error)` and rejects malformed padding; `CBC*WithIV` validate IV and ciphertext length
- `encrypt`: dropped `Iv`; `Key` must be 32 bytes; service now uses AES-256-GCM only; `NewEncryptServiceFromConfig` returns `(*EncryptService, error)`
- `random`: removed `Strings`, `Chars`, `Uppers`, `Lowers`, `Numbers`, `RangeNum` (math/rand); `UUID`, `UUIDWithLen`, `NumCode` now return `(string, error)`; `UUIDWithLen(n)` returns exactly `n` chars; added `MustToken(n)`
- `hash`: removed `Md5`; added `SHA256Hex`, `HMACSHA256`, `HMACSHA256Hex`
- `cryptox/pgp`: migrated to `github.com/ProtonMail/go-crypto/openpgp`; `EncryptBytes` signs; `DecryptBytes` requires a valid signature
- `reflectx.Struct2Map` now returns `(map[string]any, error)`

### Security

- Added `aesx.GCMEncrypt` / `GCMDecrypt` (random nonce, `nonce||ciphertext||tag`) and base64 string helpers
- PGP decryption rejects unsigned or unknown-signer messages
- `Shuffle` uses `math/rand/v2` and is documented as non-cryptographic

### Changed

- `examples/md5` renamed to `examples/sha256`

## [0.1.0] - 2026-11-07

### Added

- Subpackages: `cryptox/*`, `random`, `types`, `timex`, `jsonmap`, `reflectx`, `hash`, `encrypt`
- English README, examples, and package documentation
