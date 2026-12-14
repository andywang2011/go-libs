// Package ratelimit holds framework-agnostic rate limiters.
//
//   - Bucket: one process-local token bucket.
//   - Keyed: one token bucket per key (client IP, user id, ...), bounded in
//     memory; idle buckets are dropped.
//   - Window: a fixed-window counter shared by several processes through a
//     Counter (Redis: NewScriptCounter over any client with Eval).
//
// None of them knows about HTTP: wrap Allow in the middleware of your framework
// and choose the response yourself.
package ratelimit
