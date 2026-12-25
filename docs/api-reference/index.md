# API 参考

qtfounder 的接口目前只有 Provider API 一类：

## Provider API（HTTP 服务）

`src/provider/`（Go）——账号、家庭记忆与天气服务：把请求头里的凭据交由身份云 `qtcloud-auth` 回查，返回当前账号；`/family/*` 提供家庭与事件 REST；`/weather/today` 提供当日天气与穿衣建议。创作数据接口（`/chapters`、`/chapters/{id}`、`/memory`）已在 `0.1.0-alpha.2` 删除。

| 端点 | 说明 |
|------|------|
| `GET /healthz` | 健康检查（免鉴权） |
| `GET /version` | 发版本号（免鉴权，与 `provider/v*` tag 逐字对齐） |
| `GET /me` | 当前账号（把 `Authorization` 交身份云回查） |
| `/family/*` | 家庭与事件 REST（全部需鉴权） |
| `GET /weather/today` | 当日天气与穿衣建议（需鉴权） |

`GET /healthz` 与 `GET /version` 免鉴权，其余一律要 `Authorization: Bearer <token>`。`/me`、`/family/*` 与 `/weather/*` 都回查身份云；身份判定不本地化：令牌向身份云领取，本服务不签令牌、不存密钥、不缓存。

详细定义见 [provider.md](provider.md)。

## 身份与数据源

- 身份：身份云 `qtcloud-auth`（`<QTFOUNDER_API_BASE_URL>/qtcloud-auth/userinfo`，唯一上游）
- 持久化：家庭记忆与天气快照走 quanttide-core `storage`——`QTFOUNDER_STORE` 选驱动（`memory` 默认 / `file` / `oss`），生产 `QTFOUNDER_STORE=oss` 落私有 OSS 桶 `qtfounder-provider`（`families.json` / `weather.json`）；`QTFOUNDER_OSS_*` 配连接与凭据
- 数据源：fiction/memory 两个环境变量契约随创作数据接口一并删除（旧口径）
- 天气上游：Open-Meteo（免密钥，默认滁州坐标 `32.3219, 118.2978`；`QTFOUNDER_WEATHER_LOCATION` / `LAT` / `LON` / `API_BASE_URL` 可覆盖）

## CLI（命令行）

`src/cli/`（Rust）——四个子命令。`code`（代码四层）、`language`（文字六层）、`docs`（文档结构五层）是检查器，
`think` 管认知：`load` 看消耗落在哪，`reflect` 记一条反思，`model` 看当前模型。
消耗归因的完整口径见 [think](user-guide/think.md)，其余见 CLI 自己的文档站。
退出码约定统一：0 无问题、1 有问题、2 跑不起来。
