# Changelog


## [Unreleased]

### Fixed

- `rsax.ParsePKCS8PrivateKey` returns an error for a non-RSA key instead of panicking (SEC-009).
- **Breaking:** `timex.JSONTime` parses and formats as UTC instead of the host timezone (I18-003).

### Deprecated

- The crypto forwards (`encrypt`, `cryptox/pgp`, `cryptox/aesx` GCM helpers) stay for one more minor (S-084). They are scheduled for removal in v0.3.0 (breaking, minor bump); no earlier than 2027-03-01. Migrate to `github.com/andywang2011/go-crypto`. `go-crypto` no longer depends on `go-libs`, so the module graph is acyclic: `go-crypto` -> `go-libs` (transitional forwards).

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
