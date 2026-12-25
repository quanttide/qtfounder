# Provider 路线图

家庭记忆的数据与提醒服务（Go）。端位往这里取数据，加工只在 provider；账号一律回查身份云 qtcloud-auth。

## 现状（2026-12-26，`provider/v0.1.0-alpha.11`）

- 路由：`/healthz`、`/version`、`/me`、`/family/families` 与 `/family/families/{id}/events`、`/weather/today`；`/family/*` 与 `/weather/*` 全部经 `RequireAuth` 回查身份云
- `internal/family`：Family / Event / FamilyPatch；快照落持久层（`families.json`），未配持久层时纯内存
- `internal/weather`：Open-Meteo 当日天气 + 规则穿衣建议 + 按天缓存；上游失败回旧快照并标 `stale`；快照落持久层（`weather.json`）
- 持久层：`QTFOUNDER_STORE`（默认 memory / file / oss）走 quanttide-core-toolkit 的 `storage`（oss 驱动 blank import）；配置走 core `config.Env`，响应走 core `httpx`（`Nested`）
- 定时：FC timer 触发器 `weather-daily`（`@every 1h`，payload `weather-refresh`）触发按天刷新
- 身份回查：`/me` 与 `/family/*`、`/weather/*` 统一经 `authn.UserInfo` 回查身份云，`ErrUpstream` 时按退避重试（最多 3 次尝试，100ms / 300ms）
- 部署：`deploy-provider.yml` tag 触发 → FC 3.0，HTTP 触发器 anonymous（鉴权交给应用层）
- 没有：推送通道（第一版提醒走端位页面展示）

已知缺口：

- 快照是整份字面覆盖读写（家庭数据量小，照 qtcloud-course 惯例）：多实例并发写最后一次覆盖
- `remindDeadline` / `remindLocation` 只是 Family 字段，没有对应的出站提醒发送
- lite 三页仍是静态 `data/family.ts`，尚未接 provider 的 `/family`

## 版本计划

当前：`provider/v0.1.0-alpha.11`（0.1.0 预发布系列已开）
目标正式版：`provider/v0.1.0`——家庭记忆 + 每日天气与穿衣提醒

| 版本 | 范围 | 对应 TODO / 门禁 |
|------|------|------------------|
| `provider/v0.1.0-alpha.5`（已发） | 家庭记忆收口 | `/family` 鉴权、补测试；持久化待拍板后另发 |
| `provider/v0.1.0-alpha.6`（已发） | 天气数据与接口 | `internal/weather` 规则、`GET /weather/today`、配置与 stale 降级 |
| `provider/v0.1.0-alpha.7`（已发） | 每日计算与提醒 | FC timer 触发器、定时入口、提醒开关落地（`remindWeather`；推送通道后置） |
| `provider/v0.1.0-alpha.8`（已发） | 身份回查韧性 | `authn.UserInfo` 对 `ErrUpstream` 重试一次；移除临时探测端点 |
| `provider/v0.1.0-alpha.9`（已发） | 身份回查韧性加固 | `ErrUpstream` 最多 3 次尝试（退避 100ms / 300ms），401 仍不重试；补 `internal/authn` 单测 |
| `provider/v0.1.0-alpha.10`（已发） | OSS 持久化与 quanttide-core | `QTFOUNDER_STORE=oss` 落 OSS 桶 `qtfounder-provider`（`families.json` / `weather.json`）；引入 core `storage` / `httpx` / `config` |
| `provider/v0.1.0-alpha.11`（已发） | 默认地点改滁州 | 默认天气地点上海 → 滁州（`32.3219, 118.2978`）；缓存按地点隔离，旧城市快照不冒充 |
| `provider/v0.1.0-beta.1` | API 冻结 | 天气与家庭接口形状定稿，lite / studio 接同一接口验证，只修接口与稳定性 |
| `provider/v0.1.0-rc.1` | 功能冻结 | 只修 bug，走完成验收（线上 `/version`、鉴权、持久化、断网降级） |
| `provider/v0.1.0` | 正式版 | 去掉后缀，需人类决定发版；验收全过 |

约定：
- 每版按 `deploy-provider.yml` 发 `provider/v*` tag，三处逐字对齐：tag、`internal/version/version.go`、`CHANGELOG` 最新小节。
- 天气归属、数据源与提醒通道已于 2026-12-25 拍板（见下）；其余待拍板项未决时对应版本不开。
- 预发布阶段按 alpha → beta → rc → 正式晋级；正式版由人拍板。

## 下一步：每日天气与穿衣提醒

### 已拍板（2026-12-25）

- 天气归属：作为 provider 的 `internal/weather`，不另开 `qtcloud-weather` 仓
- 数据源与位置：Open-Meteo（免密钥），默认滁州坐标 `32.3219, 118.2978`（2026-12-26 由上海改滁州），`QTFOUNDER_WEATHER_LOCATION` / `LAT` / `LON` 可覆盖；缓存按地点隔离
- 提醒通道：第一版只做接口给端位展示（端位拉 `GET /weather/today`），消息推送后置

### 决策：第一版不接大模型（2026-12-25）

天气和穿衣建议是规则明确的确定性问题：天气 API 取字段、规则表算建议、模板填文案，不用大模型，保证结果可复现、单测可断言、没有调用成本和外部模型依赖。接口把「事实」与「文案」分开——返回结构化的 `weather` 与 `advice:{level,items,reason}`，`text` 由规则层模板拼出。以后若出现自然语言问穿衣或多因素个性化需求，再经 provider 的「模型调用」接口接入，只增强文案层，不改前端判断与测试；届时需等阶段二模型调用接口先开。

provider 留 Go（语言形态已定）；天气落在本仓：

- [x] `internal/weather`：上游客户端 + 穿衣规则（温度、温差、降雨、风速、紫外线 → 增/减衣建议）+ 当日结果缓存/快照；规则用固定夹具单测，不调真实 API（`alpha.6` 完成）
- [x] 接口：`GET /weather/today`，沿用 `handler.WriteJSON` 与统一错误体；上游失败不静默，有上次结果则回旧值并标 `stale`，无旧值回 502 `weather_upstream_unavailable`（`alpha.6` 完成）
- [x] 每日计算：`manifests/terraform/fc.tf` 新增 FC timer 触发器 `weather-daily`（`@every 1h`），`TimerRefresh` 识别事件回调 `Weather.Today`，按天缓存（`alpha.7` 完成）
- [x] 提醒投递：第一版页面展示（端位拉 `GET /weather/today`，天气快照按天缓存）；消息推送通道后置
- [x] 配置：`QTFOUNDER_WEATHER_LOCATION`、`QTFOUNDER_WEATHER_LAT`、`QTFOUNDER_WEATHER_LON`、`QTFOUNDER_WEATHER_STORE`、`QTFOUNDER_WEATHER_API_BASE_URL`；Open-Meteo 免密钥，`fc.tf` 写入默认地点/坐标（`alpha.6` 完成）
- [x] 测试与验证：`go build ./... && go vet ./... && go test ./...`；`deploy-provider.yml` 发版；线上 `/version` 与 tag 对齐（`alpha.6` 完成）

## 家庭记忆收口

- [x] `/family` 鉴权：`/family/` 子树统一经 `RequireAuth` 回查身份云，401/502 口径同 `/me`（`alpha.5` 完成）
- [x] 持久化：`QTFOUNDER_STORE=oss` 落私有 OSS 桶（`qtfounder-provider`，对象 `families.json` / `weather.json`），走 quanttide-core `storage`；`file` 给本地、`memory` 兜底（`alpha.10` 完成）
- [ ] 提醒开关接入投递通道：`remindDeadline`、`remindLocation`、`remindWeather` 字段已在，待推送通道拍板后接线
- [ ] 端位接线：lite 与 studio 走同一套 `/family` 接口和错误口径

## 不做

- 端位各存一份计算，或只在端位本地算
- 天气 / 家庭数据只在端位本地保存
- 第一版天气 / 穿衣提醒接大模型
- 三类接口没分完前写抽象层（模型调用、数据读写、任务编排，见仓根 ROADMAP）

## 验收

- 端位（lite / studio / cli）指向同一个 provider，同一动作结果形状一致
- 天气接口断网或上游坏时，返回明确错误或带 stale 标记的旧值，不静默
- 每日提醒按时送达所选通道，不依赖端位常驻
- 线上 `/family` 无凭据不放行，家庭数据持久化可验证

## 已知偏差

- `src/provider/docs/dev-guide/roadmap.md` 已删除，路线图正本收回到本文件
