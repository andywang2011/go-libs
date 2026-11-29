---
name: go-libs-dev
description: >-
  Modify, extend, or add utilities to the go-libs toolkit (hash, encrypt,
  cryptox, random, timex, types, jsonmap, reflectx). Use when the user asks to
  change go-libs itself — add a helper, fix crypto/random behavior — or a defect
  is found. Not for app-side helper code or new standalone libraries.
---

# go-libs 库开发

事实以 [CLAUDE.md](../../../CLAUDE.md) 为单一事实源；通用规范见 [docs/GO_LIBS.md](../../../../docs/GO_LIBS.md)。

## Hard rules

- 纯函数/无状态；**不放网络客户端**；新工具先判断是否该进别的库。
- 加密红线：新公开 API 仅 AES-GCM / crypto/rand / SHA-256+ / OpenPGP 签名校验；ECB/DES/CBC-key-as-IV/MD5 完整性/`math/rand` 生成密钥一律禁止；第三方协议兼容的禁用原语保持不导出。
- 已导出签名/行为变更 = 破坏性（demo 全量依赖）→ CHANGELOG + major。
- 提醒人打 tag；不碰应用侧 go.mod。

## 流程

1. 定位子包，读其 doc.go。
2. 实现 + 表驱动测试（含边界/错误路径；random 断言分布与 error）。
3. 同步子包 doc.go / example_test.go / CHANGELOG.md / README 子包列表。
4. `go build ./... && go test ./...`。
5. 提醒打 tag。

## Done checklist

- [ ] 无新外部依赖、无状态
- [ ] 加密原语符合 Secure defaults
- [ ] CHANGELOG / example 已同步；已提醒打 tag
