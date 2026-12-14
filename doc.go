// Package libs documents the go-libs module: small shared helpers used across go-* modules.
//
// Design constraints:
//   - Small, framework-agnostic helpers: no viper, no log.Fatal, no HTTP
//     framework; lifecycle only runs what the caller hands it.
//   - No global mutable state; callers pass inputs and own side effects.
//   - Prefer dedicated go-* SDK modules for network clients and IO boundaries.
//   - ConfigDefault: N/A — pure helper packages with no shared Config struct.
//
// Crypto policy: this module keeps SHA-256/HMAC (hash) and CSPRNG-backed tokens
// (random). Encryption and OpenPGP live in github.com/andywang2011/go-crypto.
// ECB, DES, MD5, and math/rand-based token helpers were removed.
//
// Packages: errgroup (errgroup with panic recovery and an optional worker pool),
// hash, jsonmap, random, reflectx, timex, types, cryptox/rsax, lifecycle
// (graceful shutdown of servers and closers), archtest (import layering
// checks for tests) and ratelimit (token bucket, keyed buckets, shared
// fixed window).
//
// This module intentionally stays minimal and standard-library only. Prefer
// dedicated go-* packages for clients (redis, mongo, httplib, etc.) rather than
// growing this umbrella module.
package libs
