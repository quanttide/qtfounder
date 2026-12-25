# CHANGELOG

## [0.1.0-alpha.11] - 2026-12-26

### Changed

- 默认天气地点由上海改为滁州（坐标 `32.3219, 118.2978`，照 Open-Meteo geocoding）：`QTFOUNDER_WEATHER_LOCATION` / `LAT` / `LON` 默认值与 `manifests/terraform/fc.tf` 同步
- 天气缓存按地点隔离：同一天也要地点一致才命中快照；换地点后不拿旧城市快照冒充（上游失败时不回旧城市 stale，改报 502）
- 测试：`internal/weather` 补「换地点强制重取」「旧城市 stale 不冒充」；仓根 e2e 地点断言改滁州；`/version` 样例同步到 `0.1.0-alpha.11`

## [0.1.0-alpha.10] - 2026-12-26

### Added

- 家庭与天气快照持久化接上 quanttide-core-toolkit 的 storage（照 qtcloud-course 惯例）：`QTFOUNDER_STORE=oss` 时落 OSS 桶（默认 `qtfounder-provider` 私有），家庭 `families.json` / 天气 `weather.json` 各一个快照对象；`file` 驱动给本地，`memory`（默认）纯内存；凭据缺失启动失败不静默降级
- 配置：`QTFOUNDER_STORE`（memory / file / oss）、`QTFOUNDER_STORE_PATH`（file 目录，默认 data）、`QTFOUNDER_OSS_ENDPOINT` / `QTFOUNDER_OSS_BUCKET` / `QTFOUNDER_OSS_ACCESS_KEY_ID` / `QTFOUNDER_OSS_ACCESS_KEY_SECRET`；移除 `QTFOUNDER_FAMILY_STORE` / `QTFOUNDER_WEATHER_STORE`
- terraform：新增私有 OSS 桶 `qtfounder-provider`（数据桶）；FC 环境变量加 `QTFOUNDER_STORE=oss` 与 `QTFOUNDER_OSS_*`；`deploy-provider.yml` 注入 `TF_VAR_oss_access_key_id/secret/endpoint`

### Changed

- 引入 `quanttide-core-toolkit/packages/go v0.1.0-alpha.6`（照 qtcloud-support / qtcloud-course 惯例）：`internal/config` 改用 core `config.Env`；响应与错误体改用 core `httpx`（`Nested`），删掉本地 `internal/handler.WriteJSON`；持久层走 core `storage` + blank import `storage/oss`
- 测试：family/weather 存储测试改用 core `storage` file 驱动与内存后端（验证快照键 `families.json` / `weather.json`）；`cmd/server` 补「oss 缺凭据报错」「file 驱动跨重启仍读回家庭」；仓根 e2e 改 `QTFOUNDER_STORE=file` + `QTFOUNDER_STORE_PATH`
- 文档：`/version` 样例同步到 `0.1.0-alpha.10`；配置与持久化说明更新

## [0.1.0-alpha.9] - 2026-12-26

### Fixed

- 身份回查偶发 502：`authn.UserInfo` 的 `ErrUpstream` 重试从一次（100ms）改为最多 3 次尝试（退避 100ms / 300ms）；凭据类错误仍不重试；新增 `internal/authn` 单测（瞬态重试、401 不重试、退避耗尽、取消即退）

### Changed

- `docs/api-reference/provider.md`：身份回查重试说明与 `/version` 样例同步到 `0.1.0-alpha.9`

## [0.1.0-alpha.8] - 2026-12-26

### Fixed

- 身份回查瞬时上游故障导致 502：新增 `internal/authn`，`ErrUpstream` 时重试一次（100ms）；401/令牌类错误不重试；`/me`、`/family/*`、`/weather/*` 共用
- `TestTimerRefresh` 的 mock 日期改为按上海当天日期生成，跨零点不再失败

### Changed

- 移除排查用的临时诊断端点 `/healthz/deps`（诊断确认 FC 可访问身份云与 Open-Meteo）
- 文档：`/version` 样例同步到 `0.1.0-alpha.8`；补身份回查重试说明

## [0.1.0-alpha.7] - 2026-12-25

### Added

- 每日计算：`manifests/terraform/fc.tf` 新增 FC timer 触发器 `weather-daily`（`@every 1h`，payload `weather-refresh`）；自定义运行时事件经 `middleware.TimerRefresh` 识别（POST body 含 payload）并调用 `weather.Service.Today`，按天缓存、同一天只取一次上游
- 家庭模型新增 `remindWeather` 提醒开关（bool，缺省 `false`；`FamilyPatch` 可部分更新），与 `remindDeadline` / `remindLocation` 并列
- 测试：`cmd/server` 补 timer 触发（204、同日只打一次上游、普通 POST 不误触发）；family 单测与仓根 e2e 补 `remindWeather`

### Changed

- `cmd/server`：`buildRouter` 返回 `http.Handler`，外层挂 `TimerRefresh`；正常路由不受影响
- `docs/api-reference/provider.md`：Family 提醒开关字段说明与天气每日刷新；`/version` 样例同步到 `0.1.0-alpha.7`

## [0.1.0-alpha.6] - 2026-12-25

### Added

- 每日天气与穿衣建议：`internal/weather`（`client.go` 调 Open-Meteo 取当日六项指标、`advice.go` 规则算建议、`store.go` 快照、`service.go` 按天缓存且上游失败回旧快照标 `stale`）；`GET /weather/today` 需身份，错误码 `weather_upstream_unavailable`（502）
- 决策：天气归属 provider `internal/weather`；数据源 Open-Meteo（免密钥，默认上海 31.2304/121.4737，可 `QTFOUNDER_WEATHER_LOCATION`/`LAT`/`LON`/`API_BASE_URL` 覆盖）；提醒第一版只做接口给端位展示
- 配置：`QTFOUNDER_WEATHER_LOCATION`、`QTFOUNDER_WEATHER_LAT`、`QTFOUNDER_WEATHER_LON`、`QTFOUNDER_WEATHER_STORE`、`QTFOUNDER_WEATHER_API_BASE_URL`；`manifests/terraform/fc.tf` 写入默认地点/坐标
- 测试：`internal/weather` 单测（上游解析、规则表、同天缓存、stale 回退、快照持久化、handler 200/502）；`cmd/server` 补 `/weather/today` 无凭据 401；仓根 e2e 启本地天气 mock

### Changed

- `docs/api-reference/provider.md` / `index.md` 补 `/weather/today`；`/version` 样例同步到 `0.1.0-alpha.6`

## [0.1.0-alpha.5] - 2026-12-25

### Added

- `/family/*` 接入身份云鉴权：`/family/` 子树所有路由须带 `Authorization`，先由 `middleware.RequireAuth` 回查 `qtcloud-auth`；失败沿用 toolkit 的 401（`authorization_required` / `token_revoked` / `token_expired`）与 502 `auth_upstream_unavailable`，不放行
- 测试：`cmd/server` 补 `/family` 无凭据 401、带令牌 200、上游故障 502 用例；仓根 e2e 启本地身份云 mock，家庭记忆用例统一带 `Authorization`

### Changed

- `cmd/server` 路由：`/family/` 挂到鉴权中间件后的子 mux；`/healthz`、`/version`、`/me` 语义未动
- `docs/api-reference/provider.md`：补 `/family/*` 端点与鉴权要求，`/version` 样例同步到 `0.1.0-alpha.5`

## [0.1.0-alpha.4] - 2026-12-21

### Changed

- HTTP 触发器放开写方法：`methods` 由 `["GET","OPTIONS"]` 扩到 `["GET","POST","PUT","DELETE","OPTIONS"]`——家庭记忆有写操作，只给 GET 会把 POST/PUT/DELETE 拒在边缘（现场表现像 404，不像鉴权问题）

### Fixed

- 线上 `/version`、`/me`、`/family/*` 全部 404 的根因不在应用：网关登记表里 qtfounder 只有旧的三条（`/qtfounder/health`→`/health`、已删的 chapters 与 memory）。网关侧登记已另行补齐（范畴仓 `categories/quanttide-platform/scripts/api-gateway/deploy.sh`）

## [0.1.0-alpha.3] - 2026-12-21

### Added

- 家庭记忆服务端：`internal/family`（`model.go` 的 Family / Event / FamilyPatch，`store.go` 的内存存储 + `QTFOUNDER_FAMILY_STORE` 非空时 JSON 快照落盘（临时文件 + rename、坏文件回落空存储、重启续发 id）、`handler.go` 的家庭与事件 REST）
- 路由：`GET/POST /family/families`、`GET/PUT/DELETE /family/families/<built-in function id>`、`GET/POST /family/families/<built-in function id>/events`；创建 201（带 Location）、非法 400、不存在 404、冲突 409；错误形状与身份云一致
- 测试：store 增删改查与持久化、handler 的 201/400/404/204、空列表回 `[]` 非 `null`、并发建家庭与并发写事件（`-race` 通过）

### Changed

- `internal/config` 新增 `FamilyStore`（读 `QTFOUNDER_FAMILY_STORE`，缺省纯内存）；`cmd/server` 仅在 `buildRouter` 追加 family 路由，`/healthz`、`/version`、`/me` 语义未动
- 上一版遗留的 Unreleased 条目（chapters 详情接口、RS256 双层鉴权、`cmd/mint`、JWT 触发器）随旧架构退役一并清出，不在本版发布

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
