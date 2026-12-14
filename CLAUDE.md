# go-libs AI 开发上下文

> 单一事实源（中文）。`AGENTS.md` 是指向本文件的符号链接。
> monorepo 规则见 [../AGENTS.md](../AGENTS.md)；建库/发布规范见 [../docs/GO_LIBS.md](../docs/GO_LIBS.md)；职责索引见 [../GO_MODULES.md](../GO_MODULES.md)。

## 定位

- 独立 module `github.com/andywang2011/go-libs`：**跨库小工具集合**（纯函数，无网络客户端）。
- 不依赖其他 go-*；消费方：go-app-kit 及全部 demo-*。已发布 v0.2.0。

## Commands

```bash
go build ./... && go test ./...
go doc ./hash   # 按子包查
```

## 子包地图

| 子包 | 能力 | 红线 |
|---|---|---|
| `hash` | SHA-256 / HMAC-SHA256 | 禁加 MD5/SHA1 对外 API（完整性用途） |
| `cryptox/rsax` | 仅遗留 RSA 辅助（解析 PEM/base64、PKCS1v15/PSS、OAEP 分块）；新代码用 go-crypto | 签名/加密拒绝 <2048 位；禁 ECB/DES/CBC |
| `errgroup` | errgroup + panic 恢复 + 可选 worker 池（源自 x/sync，BSD-3） | 单次使用；保留 errgroup/LICENSE |
| `random` | CSPRNG token / UUID | 必须 `crypto/rand`；返回 error（不 panic） |
| `timex` | JSON 友好时间类型 | 序列化格式是契约 |
| `types` / `jsonmap` / `reflectx` | 集合 / map / 反射辅助 | 纯函数，无状态 |

## 设计约束（doc.go 为事实源）

- 纯函数/无状态工具；**不放网络客户端**（那是各 SDK 库职责）。
- 密钥/token 生成一律 CSPRNG；错误返回 `error`。
- 多子包库：README 只列子包一行链接，API 写各子包 doc.go。

## 改库规则

- 已导出函数签名/行为变更 = 破坏性 → CHANGELOG + major（demo 全量依赖）。
- 新增加密原语须符合 Secure defaults（AES-GCM / crypto/rand / SHA-256+）；为第三方协议兼容保留的禁用原语必须**不导出**。
- 行为变更 → CHANGELOG + 提醒人打 tag；不碰应用侧 go.mod、不加 replace。
- 测试：每子包表驱动 + 边界；`doc_test.go` 保持可运行。

## 文档索引

[doc.go](doc.go) · [README.md](README.md) · [CHANGELOG.md](CHANGELOG.md) · [examples/](examples/) · [../docs/GO_LIBS.md](../docs/GO_LIBS.md)
