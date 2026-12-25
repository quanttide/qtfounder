# Studio 文档

## 定位

qtfounder 是家庭记忆应用：记住家里东西放在哪、快递到没到，家人共用。studio 是它的 Flutter 桌面端端位。

**当前状态（`studio/v0.1.0-alpha.8`）：接入 qtcloud-auth 账号登录、侧边栏导航（家庭记忆 / 今天穿什么），已接上 provider，首屏家庭记忆、天气卡片与提醒开关可用；线上站点 `studio.founder.quanttide.com`。** 原 `lib/asset`（资产抽查）、`lib/data`（标注规则设计）、`lib/meta`（契约元数据）三块已整体清空，见 [CHANGELOG](../CHANGELOG.md)。

## 当前形态

- 未登录时：`lib/screens/login_screen.dart` 的 `LoginScreen` 让用户输手机号/用户名 + 密码，经 `lib/repos/auth_repository.dart` 调身份云 qtcloud-auth `POST {authBase}/oauth/token`（`grant_type=password`）换 `access_token`，令牌经 `lib/token_store.dart` 存本机浏览器（localStorage）；`--dart-define=QTFOUNDER_AUTH_API_URL` 覆盖身份云基址，`--dart-define=QTFOUNDER_API_TOKEN` 可作本地联调默认令牌
- 已登录时：`lib/screens/workspace_shell.dart` 的 `WorkspaceShell` 给侧边栏（宽 220 / 窄屏 76 图标栏）+ 内容区：家庭记忆（`HomeScreen`）与今天穿什么（`WeatherScreen`）两项，底部「退出登录」；`HomeScreen` 读 `/family/families`、`/family/families/{id}/events` 与 `/weather/today`，首屏展示家人 / 东西放在哪 / 快递与动态 / 今天穿什么；空家庭时「新建家庭」弹窗调 `POST /family/families`；支持切换家庭、刷新、记一条（POST 事件）、切换三个提醒开关（PUT 家庭）；`authorization_required` 错误可重新登录
- 数据层：`lib/models/family.dart`（Family / FamilyEvent）、`lib/models/weather.dart`（WeatherDaily / WeatherAdvice / WeatherSnapshot）；`lib/repos/family_repository.dart`（`FamilyRepository` 提供 `fetchFamilies` / `fetchEvents` / `addEvent` / `updateFamily` / `fetchWeatherToday`，错误按 provider 统一错误体转 `ProviderException`）
- 没有：命名路由、本机通知、短信/刷新令牌登录（只做密码模式，token 过期 401 后重新登录）
- 线上：<https://studio.founder.quanttide.com/>（`deploy-studio.yml`：`studio/*` tag → OSS `qtfounder-studio` → CDN）

## 文档

- [架构](architecture.md)：当前分层与重设约束
- [路线图](../ROADMAP.md)：当前状态与下一步

## 维护规则

文档跟着代码走：新增能力时更新对应文档，能力未实现时标为规划，不把已删除或归档代码的设计写成当前实现。子模块文档不链接父仓文件，跨仓库历史只写路径文本。
