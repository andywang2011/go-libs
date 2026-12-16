# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.5.1] - 2026-12-16

### Documentation

- `README.md` carries the standard badge row (pkg.go.dev, the `test` workflow, the licence), so the published repository states its build and licence status up front.
- The `Examples` section now states where runnable examples are, rather than asking the reader to go looking in the test files.
- The AI agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) are now in English, so a consumer's coding agent can read the architecture rules it is expected to follow. `scripts/check_no_han.py` no longer exempts them, and now also covers `.mdc` and `.sql`, so this cannot regress.
- Corrected the subpackage lists: they advertised an `encrypt` subpackage that does not exist, and omitted `errgroup`, `lifecycle`, `archtest` and `ratelimit`. `cryptox` is `cryptox/rsax`.
- Agent-context files (`CLAUDE.md` / `AGENTS.md`, `.claude/skills/*/SKILL.md`, `.cursor/rules/*.mdc`) no longer link to monorepo files that are not published with this repository; those references are now plain text. The `.cursor/rules` glob matches this repository's own files instead of a path that only exists in the monorepo.
- Added the missing English godoc on `archtest.Violation.String`, `errgroup.PanicError.Error` and `lifecycle.CloseTimeoutError.Error`, so every exported identifier in this module is documented on pkg.go.dev.
- Added the Keep a Changelog preamble. Removed a link to an `examples/` directory that does not exist.

## [0.5.0] - 2026-12-14

### Added

- `lifecycle` (from go-app-kit): `Serve` drains servers then closes dependencies with separate budgets; `Application` closer registry; `CloseBounded`.
- `archtest` (from go-app-kit): import layering rules for a module's tests.
- `ratelimit` (core of go-app-kit's rate-limit middleware, now framework-agnostic): `Bucket`, `Keyed` (per-key buckets, bounded memory), `Window` fixed-window limiter over a `Counter`, `NewScriptCounter` / `IncrWindowScript` for Redis.

### Security

- `rsax`: signing and verification accept only SHA-256, SHA-384, SHA-512, SHA-512/256 and SHA-3 (`ErrWeakHash` for MD5, SHA-1, SHA-224, none). **Behaviour change** for callers that passed `crypto.SHA1`.
- `rsax`: `EncryptWithOAEP` / `DecryptWithOAEP` refuse input above `MaxOAEPBytes` (1 MiB, `ErrTooLarge`), a nil hash, and ciphertext that is not a whole number of RSA blocks, before any private-key operation (CPU-exhaustion guard).

### Fixed

- `timex.JSONTime.Scan` accepts `string` and `[]byte` columns (MySQL without `parseTime=true`) as UTC.

### Fixed

- `jsonmap.JSONMap.Scan` and `timex.JSONTime.Scan` return an empty value for a NULL column instead of an error; reading any nullable column failed before.
- `JSONMap.UnmarshalJSON` / `JSONTime.UnmarshalJSON` treat JSON `null` as the `encoding/json` convention (nil map / no-op) and leave the value unchanged on a parse error instead of overwriting it.
- `types.Set`: the zero value is usable; `Add` on `var s types.Set[T]` panicked.
- `errgroup`: a pooled callback that calls `runtime.Goexit` (for example `t.FailNow`) stranded the queued callbacks and `Wait` hung. A replacement worker is now started.
- `rsax`: no more panics for nil keys or an unlinked `crypto.Hash`; PEM block types must match the function (a PKCS#1 block given to the PKCS#8 parser is a clear error); base64 keys with line breaks parse.

### Security

- `rsax.Sign*` and `rsax.EncryptWithOAEP` reject RSA keys shorter than `MinKeyBits` (2048) with `ErrWeakKey`. Verification and decryption still accept shorter keys. **Behaviour change.**

### Added

- `hash.HMACSHA256Equal` (constant-time tag check); `rsax.ErrInvalidKey`, `ErrWeakKey`, `ErrHashUnavailable`, `MinKeyBits`.

### Changed

- `types.Ordered` is now an alias of `cmp.Ordered` (identical constraint).
- `rsax` split into `keys.go`, `sign.go`, `oaep.go`; error messages of the parsers are now prefixed `rsax:`.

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
