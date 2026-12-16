---
name: go-libs-dev
description: >-
  Modify, extend, or add utilities to the go-libs toolkit (hash, cryptox,
  errgroup, random, timex, types, jsonmap, reflectx, lifecycle, archtest,
  ratelimit). Use when the user asks to change go-libs itself — add a helper,
  fix crypto/random behavior — or a defect is found. Not for app-side helper
  code or new standalone libraries.
---

# Working on the go-libs toolkit

[CLAUDE.md](../../../CLAUDE.md) is the single source of truth; the
contributor rules are in [CONTRIBUTING.md](../../../CONTRIBUTING.md).

## Hard rules

- Pure functions, stateless. **No network clients.** Before adding a utility, decide whether it belongs in a different library.
- Crypto red lines: a new public API may use only AES-GCM, `crypto/rand`, SHA-256 or better, and OpenPGP signature verification. ECB, DES, CBC-with-key-as-IV, MD5 for integrity, and `math/rand` for key generation are all forbidden. A forbidden primitive kept for third-party protocol compatibility stays unexported.
- A change to an exported signature or behaviour is breaking, because every demo-* depends on this → CHANGELOG plus a major version.
- Ask the maintainer to tag; do not touch the application side's `go.mod`.

## Procedure

1. Find the right subpackage and read its `doc.go`.
2. Implement, with table-driven tests covering edges and error paths. For `random`, assert both the distribution and the error.
3. Keep the subpackage's `doc.go`, `example_test.go`, `CHANGELOG.md` and the README's subpackage list in step.
4. Run `go build ./... && go test ./...`.
5. Ask the maintainer to tag.

## Done checklist

- [ ] No new external dependency; stateless
- [ ] Cryptographic primitives meet the secure defaults
- [ ] CHANGELOG and examples are in step, and a tag has been requested
