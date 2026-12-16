# Provider ROADMAP

量潮创始人账号服务端（Go）——把身份判定交给身份云，本服务只做透传与口径统一。

## 已定（2026-12-16，`provider/v0.1.0-alpha.2`）

- 鉴权形态已定：接身份云 `qtcloud-auth`，不再自签 JWT。应用层只把 `Authorization` 回查 `<API_BASE_URL>/qtcloud-auth/userinfo`，不解析、不验签、不缓存
- 旧架构已清空：`/chapters`、`/chapters/{id}`、`/memory` 与 fiction/memory 数据源契约、`cmd/mint`、触发器侧的 JWT 验签一并删除
- 发版＝`provider/v*` tag；流水线先跑质量门禁与版本号对齐校验再部署
- 常驻端点：`GET /healthz`（探活）、`GET /version`（发版验收）、`GET /me`（账号）

## 待开（仓根 ROADMAP 阶段二）

共用后台计算的第一条真实接口，仓根 ROADMAP 定了先分三类——模型调用、数据读写、任务编排，每类只开一条；三类没分完之前不写抽象层。落到本模块要做的是：第一条接口落地时沿用现有的身份回查与错误口径，不另起一套鉴权。

## 验证标准

- `go build ./... && go vet ./... && go test ./...` 全过
- 线上 `GET /version` 与推上去的 tag 逐字一致
- `GET /me` 无凭据 401、带身份云令牌 200、身份云不可用 502
