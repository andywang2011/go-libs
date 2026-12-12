// Package libs documents the go-libs module: small shared helpers used across go-* modules.
//
// Design constraints:
//   - Pure helpers only: no viper, no log.Fatal, no process lifecycle.
//   - No global mutable state; callers pass inputs and own side effects.
//   - Prefer dedicated go-* SDK modules for network clients and IO boundaries.
//   - ConfigDefault: N/A — pure helper packages with no shared Config struct.
//
// Crypto policy: this module keeps SHA-256/HMAC (hash) and CSPRNG-backed tokens
// (random). Encryption and OpenPGP live in github.com/andywang2011/go-crypto.
// ECB, DES, MD5, and math/rand-based token helpers were removed.
//
// Packages: errgroup (errgroup with panic recovery and an optional worker pool),
// hash, jsonmap, random, reflectx, timex, types and cryptox/rsax.
//
// This module intentionally stays minimal and standard-library only. Prefer
// dedicated go-* packages for clients (redis, mongo, httplib, etc.) rather than
// growing this umbrella module.
package libs
