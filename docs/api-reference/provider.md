# Provider API 参考

账号、家庭记忆与天气服务（`src/provider/`，Go）。对外接口：探活、版本、当前账号、`/family/*` 家庭记忆 REST 与 `/weather/today` 天气与穿衣建议。

创作数据接口（`/chapters`、`/chapters/{id}`、`/memory`）与自签 JWT 鉴权已在 `0.1.0-alpha.2` 删除；两类请求现在返回 404。

## 服务启动

```bash
cd src/provider
QTFOUNDER_ADDR=:8080 \
QTFOUNDER_API_BASE_URL=https://api.quanttide.com \
  go run ./cmd/server
```

## 鉴权

身份判定不本地化：本服务不签令牌、不存密钥、不缓存，只把请求头 `Authorization` 原样交给身份云 `qtcloud-auth` 回查。`/me` 与 `/family/*` 都要身份，`/family/` 子树统一由 `RequireAuth` 中间件挡在进入处理器前。身份回查遇到上游瞬时故障（`ErrUpstream`）会按退避重试（最多 3 次尝试，间隔 100ms / 300ms），凭据类错误不重试：

```bash
curl -H "Authorization: Bearer <access token 或 qtpat_ 个人访问令牌>" \
  http://127.0.0.1:8080/me
```

令牌向身份云（qtcloud-auth）领取。上游地址由 `QTFOUNDER_API_BASE_URL` 派生——`<base>/qtcloud-auth/userinfo`，是唯一上游，别在别处再拼一条地址。

## 端点

### GET /healthz

健康检查，免鉴权，不依赖任何上游。

**响应**：
```json
{"status": "ok"}
```

### GET /version

发版本号，免鉴权。取值来自 `internal/version/version.go`，与触发部署的 `provider/v*` tag、`src/provider/CHANGELOG.md` 最新小节号逐字相同——上线验收靠它比对线上与 tag。

**响应**：
```json
{"version": "0.1.0-alpha.10"}
```

### GET /me

当前账号，需带 `Authorization: Bearer <token>`。成功时把身份云返回的账号字段整份给出。

**响应**（200）：
```json
{
  "sub": "sub-1",
  "username": "zhangsan",
  "email": "zhangsan@example.com",
  "phone": "",
  "phone_verified": false,
  "nickname": "张三",
  "picture": "",
  "role": "",
  "updated_at": "2026-08-15T00:00:00Z"
}
```

| 字段 | 说明 |
|------|------|
| `sub` | 账号主键（唯一稳定标识；回包无 `sub` 按上游故障处理） |
| `username` / `email` / `phone` | 账号标识 |
| `nickname` / `picture` | 展示用 |
| `role` | 平台角色（`admin` 或空），判管理员只看它，本服务不维护名单 |
| `updated_at` | 身份云实际回的是账号创建时间，不是最后更新时间 |

### /family/families、/family/families/{id} 与 /family/families/{id}/events

家庭记忆 REST。`/family/` 子树全部需带 `Authorization: Bearer <token>`，由 `RequireAuth` 中间件提前把 `Authorization` 交身份云回查；未带、无效或上游故障的响应口径同下「错误」。

| 方法与路径 | 说明 |
|------------|------|
| `GET /family/families` | 列出家庭（`{"families":[],"count":0}`） |
| `POST /family/families` | 创建家庭（201 + `Location`，非法 400，冲突 409） |
| `GET /family/families/{id}` | 取单个家庭（不存在 404） |
| `PUT /family/families/{id}` | 部分更新家庭（缺省字段不动） |
| `DELETE /family/families/{id}` | 删除家庭（204） |
| `GET /family/families/{id}/events` | 事件列表 |
| `POST /family/families/{id}/events` | 追加事件（201） |

Family 的提醒开关字段：`remindDeadline`、`remindLocation`、`remindWeather`（均为 bool，缺省 `false`）。

### GET /weather/today

当日天气与穿衣建议，需带 `Authorization`。上游取 Open-Meteo 当日六项指标（免密钥），按规则表算建议（不接大模型），同一天命中快照不重复请求上游；上游失败时若有旧快照回旧值并标 `stale`，没有旧快照则 502 `weather_upstream_unavailable`。

**响应**（200）：
```json
{
  "date": "2026-12-25",
  "location": "滁州",
  "weather": {
    "tempMin": 1.5,
    "tempMax": 7.9,
    "precipitationProbability": 100,
    "windSpeedMax": 19.6,
    "uvIndexMax": 4,
    "weatherCode": 55,
    "description": "毛毛雨"
  },
  "advice": {
    "level": "寒冷",
    "items": ["厚外套", "带伞"],
    "reason": "降水概率 100%",
    "text": "今天毛毛雨，2~8°C，建议厚外套、带伞。"
  },
  "stale": false,
  "fetchedAt": "2026-12-25T08:00:00+08:00"
}
```

每日刷新：FC timer 触发器 `weather-daily` 每小时投递 `weather-refresh`（自定义运行时事件经 `TimerRefresh` 识别，回调 204）；同一天命中缓存只真正请求一次上游，失败可在下一次触发时重试。

配置：`QTFOUNDER_WEATHER_LOCATION`（默认滁州）、`QTFOUNDER_WEATHER_LAT` / `QTFOUNDER_WEATHER_LON`（默认 32.3219 / 118.2978）、`QTFOUNDER_WEATHER_API_BASE_URL`（默认 `https://api.open-meteo.com`）。快照按「日期 + 地点」命中：同一天换了地点也会重取，不拿旧城市快照冒充。

## 持久化

家庭记忆（`families.json`）与天气快照（`weather.json`）走 quanttide-core-toolkit 的 `storage`（与 qtcloud-course 同一套）：`QTFOUNDER_STORE` 选驱动——`memory`（默认，纯内存）/ `file`（本地目录）/ `oss`（生产，私有 OSS 桶，FC 容器回收数据仍在）。

| 环境变量 | 说明 |
|----------|------|
| `QTFOUNDER_STORE` | `memory`（默认）/ `file` / `oss` |
| `QTFOUNDER_STORE_PATH` | `file` 驱动的本地目录，默认 `data` |
| `QTFOUNDER_OSS_BUCKET` | `oss` 驱动的桶名（生产 `qtfounder-provider`），缺了启动失败 |
| `QTFOUNDER_OSS_ENDPOINT` | OSS Endpoint，默认 `oss-cn-hangzhou.aliyuncs.com` |
| `QTFOUNDER_OSS_ACCESS_KEY_ID` / `QTFOUNDER_OSS_ACCESS_KEY_SECRET` | OSS 凭据，`oss` 驱动必需；缺了启动失败，不静默降级 |

快照整份对象读写（一次写入整份 JSON）：家庭数据量小，照 qtcloud-course 每表一个对象的惯例；多实例并发写为最后一次覆盖。

## 错误

错误体统一 `{"error":{"code":...,"message":...}}`。四类失败语义按身份云 toolkit 换算：

| 状态码 | code | 场景 |
|--------|------|------|
| 401 | `authorization_required` | 没带凭据，或凭据无效 |
| 401 | `token_revoked` | 个人访问令牌已撤销（提示重新创建，不是怀疑密码） |
| 401 | `token_expired` | 凭据已过期（重新登录） |
| 502 | `auth_upstream_unavailable` | 身份云不可用或回包不可解析（含无 `sub`）——身份判定失败不放行 |

401 均带 `WWW-Authenticate` 挑战头（RFC 6750 §3），502 不带。

## 部署

- FC 函数 `qtfounder-prod`，custom.debian12 + ZIP，包内只有 `bootstrap` 一个二进制（已无数据快照）
- 持久层：`QTFOUNDER_STORE=oss` 落私有 OSS 桶 `qtfounder-provider`（`families.json` / `weather.json`）；容器回收或重部署数据仍在
- HTTP 触发器 `authType=anonymous`：身份判定全在应用层回查身份云，边上不做 JWT 验签
- 发版＝推 `provider/v*` tag；`deploy-provider.yml` 先跑 `go build/vet/test` 与「tag 号 == version.go」校验，全绿才打包上传并 terraform apply
