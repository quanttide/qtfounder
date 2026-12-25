# Studio 文档

## 定位

qtfounder 是家庭记忆应用：记住家里东西放在哪、快递到没到，家人共用。studio 是它的 Flutter 桌面端端位。

**当前状态（`studio/v0.1.0-alpha.4`）：已接上 provider，首屏家庭记忆、天气卡片与提醒开关可用；线上站点 `studio.founder.quanttide.com`。** 原 `lib/asset`（资产抽查）、`lib/data`（标注规则设计）、`lib/meta`（契约元数据）三块已整体清空，见 [CHANGELOG](../CHANGELOG.md)。

## 当前形态

- 无令牌时：`lib/main.dart` 的 `TokenPage` 让用户粘贴个人访问令牌，令牌经 `lib/token_store.dart` 存本机浏览器（localStorage），不随构建产物下发；`--dart-define=QTFOUNDER_API_TOKEN` 仍可作默认令牌，`--dart-define=QTFOUNDER_API_BASE_URL=...` 覆盖 provider 地址（默认线上 FC 触发器）；首页右上角「更换令牌」或 `authorization_required` 错误可回到粘贴页
- 带令牌时：`lib/screens/home_screen.dart` 读 `/family/families`、`/family/families/{id}/events` 与 `/weather/today`，首屏展示家人 / 东西放在哪 / 快递与动态 / 今天穿什么；支持切换家庭、刷新、记一条（POST 事件）、切换三个提醒开关（PUT 家庭）
- 数据层：`lib/models/family.dart`（Family / FamilyEvent）、`lib/models/weather.dart`（WeatherDaily / WeatherAdvice / WeatherSnapshot）；`lib/repos/family_repository.dart`（`FamilyRepository` 提供 `fetchFamilies` / `fetchEvents` / `addEvent` / `updateFamily` / `fetchWeatherToday`，错误按 provider 统一错误体转 `ProviderException`）
- 没有：导航栏、命名路由、本机登录、本机通知
- 线上：<https://studio.founder.quanttide.com/>（`deploy-studio.yml`：`studio/*` tag → OSS `qtfounder-studio` → CDN）

## 文档

- [架构](architecture.md)：当前分层与重设约束
- [路线图](../ROADMAP.md)：当前状态与下一步

## 维护规则

文档跟着代码走：新增能力时更新对应文档，能力未实现时标为规划，不把已删除或归档代码的设计写成当前实现。子模块文档不链接父仓文件，跨仓库历史只写路径文本。
