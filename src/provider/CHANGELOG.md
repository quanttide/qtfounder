# CHANGELOG

## [Unreleased]

### Added

- `GET /chapters/{id}` 章节详情接口（目标 2 首项）：返回正文内容；id 只在改稿目录文件名清单里比对、不拼进路径（越界形状 404），不存在 404 而非 500；lite 章节详情页消费

### Changed

- 鉴权从共享静态密钥改为 RS256 JWT，双层校验（FC 触发器 + 应用层中间件）：
  - 应用层 `JWTAuth`（`internal/creative/auth.go`）只认 `Authorization: Bearer` 头，算法钉死 RS256，`exp` 必填
  - FC 触发器 `authType=jwt`，JWKS 见 `manifests/terraform/jwks.json`，`/healthz` 白名单免验
  - 新增 `cmd/mint`：用本机私钥签发令牌，公钥随 terraform 注入，私钥不进仓库
  - `QTFOUNDER_SECRET_KEY` 变量、GitHub secret 依赖与 `tfstate` 明文落盘一并移除
- `GET /health` 更名为 `GET /healthz`，FC 健康检查同步改为探 `/healthz`
- 部署：代码包 OSS 对象名带 git sha——同名对象重复上传时 FC 不会重新拉取代码，此前部署新代码可能仍跑旧版本

### Removed

- `?key=` 查询参数携带密钥的通路（URL 会把密钥带进访问日志与历史）

### Fixed

- 列表端点在无数据时返回 `[]` 而非 `null`：nil 切片经 json 编码成 `null`，线上 `/memory` 数据源目录对不上恒为空表，`null` 击穿客户端数组假设（lite H5 因此白屏）；补空数据源测试
- CORS 预检 OPTIONS 在鉴权前短路返回 204（`Preflight` 中间件）：浏览器规范要求预检 2xx，此前预检落到应用层 401，跨端页面（lite H5）会被判网络错误；`Access-Control-*` 响应头由 FC 网关补

## [0.1.0-alpha.2] - 2026-12-16

### Added

- `GET /me` 账号接口：把请求头 `Authorization` 原样交给身份云 `qtcloud-auth`（`<QTFOUNDER_API_BASE_URL>/qtcloud-auth/userinfo`，走 `quanttide-auth-toolkit` 的 `pkg/identity`），成功返回账号整份字段；身份判定不本地化，不解析 JWT、不验签、不缓存（撤销要即时生效）
- 失败口径统一按 toolkit 换算：`token_revoked` / `token_expired` / `authorization_required` 三类 401 各带 `WWW-Authenticate` 挑战头，其余（含上游不可用、回包无 `sub`）一律 502 `auth_upstream_unavailable`，绝不放行
- 配置只留两项：`QTFOUNDER_ADDR`、`QTFOUNDER_API_BASE_URL`（默认 `https://api.quanttide.com`，身份云从它派生，是唯一上游）

### Removed

- 创作数据接口全部下线：`GET /chapters`、`GET /chapters/{id}`、`GET /memory` 与 `internal/creative` 整个包（数据源 fiction/memory 架构作废，两条路径在当前数据仓里也早已读不到）
- 自签 RS256 JWT 鉴权整套退役：应用层 `JWTAuth` 中间件、`cmd/mint` 签发工具、`manifests/terraform/{jwks.json,jwt_public_key.pem}`、`QTFOUNDER_JWT_PUBLIC_KEY` 环境变量；FC 触发器由 `authType=jwt` 改 `anonymous`（身份判定全在应用层回查身份云，边上再验一遍会把身份云的令牌当陌生凭据拦掉）
- 数据源契约与快照：`QTFOUNDER_FICTION_PATH`、`QTFOUNDER_MEMORY_PATH` 两个环境变量，以及部署 workflow 里 checkout fiction/memory 两仓、把数据打进 ZIP 的步骤（包内只剩 `bootstrap`）；Dockerfile 同步去掉数据拷贝

### Changed

- 代码结构按同族 provider 重排：`internal/config`（配置与 `AuthBase`）、`internal/handler`（`MeHandler` 与 `WriteJSON`）、`internal/middleware`（`Preflight` CORS 预检）、`internal/version`
- 依赖新增 `github.com/quanttide/quanttide-auth-toolkit/packages/go v0.1.1`，Go 版本要求随之到 `1.26.4`
- 镜像/包体与 FC 环境变量同步收敛；`GET /healthz`（探活）与 `GET /version`（发版验收）保持不变

## [0.1.0-alpha.1] - 2026-12-16

### Added

- `GET /version`：返回 provider 版本号（`internal/version/version.go`），与 `provider/v*` tag、本 CHANGELOG 小节号三者逐字对齐；只吐版本号不含数据，与 `/healthz` 同级免鉴权（应用层 `JWTAuth` 与 FC 触发器 whitelist 两处同步）

### Changed

- 发版方式改为 tag 触发：`deploy-provider.yml` 从 `main` 分支 push 改为 `provider/v*` tag 触发，不再在 main 上推代码时自动上线；流水线新增质量门禁（`go build` / `vet` / `test`）与「tag 号 == `version.go`」校验，版本号对不上不发包

## [0.1.0] - 2026-08-15

### Added

- src/provider：Go 创作数据 API（参考 qtdata provider 模式）
  - `GET /chapters`：改稿章节（fiction/职场言情/4_改稿，数值排序）
  - `GET /memory`：memory 文档（roadmap/ + context/）
  - `GET /health`
  - 数据源环境变量与 Studio 共用（QTFOUNDER_FICTION_PATH / QTFOUNDER_MEMORY_PATH）
  - 真实数据源测试（章节排序 + 文档读取）
