# 架构

## 当前分层

```text
lib/main.dart                               入口：StudioApp（未登录展示登录页，已登录进首屏）
lib/config.dart                             运行期配置：provider 与身份云（qtcloud-auth）基址、令牌（dart-define / 登录）
lib/token_store.dart                        令牌本机持久化（shared_preferences，Web 落 localStorage）
lib/models/family.dart                      Family / FamilyEvent（对齐 provider 字段）
lib/models/weather.dart                     WeatherDaily / WeatherAdvice / WeatherSnapshot（对齐 /weather/today）
lib/repos/auth_repository.dart              AuthRepository：身份云 OAuth 密码模式登录（/oauth/token）换 access_token、存/清本机、AuthException
lib/repos/family_repository.dart            FamilySource 抽象与 FamilyRepository（http + 统一错误体；fetchFamilies / createFamily / fetchEvents / addEvent / updateFamily / fetchWeatherToday）
lib/screens/login_screen.dart                LoginScreen：手机号/用户名 + 密码登录页
lib/screens/workspace_shell.dart            WorkspaceShell：固定侧边栏（家庭记忆 / 今天穿什么 / 退出登录）+ IndexedStack 内容区
lib/screens/weather_screen.dart              WeatherScreen：今天穿什么子页（fetchWeatherToday）
lib/screens/home_screen.dart                首屏家庭记忆：家人 / 提醒开关 / 东西放在哪 / 快递与动态 / 今天穿什么；空家庭时新建家庭、写事件、切家庭、刷新
lib/widgets/section_card.dart               SectionCard：首屏与子页共用的分组卡片
lib/widgets/weather_card.dart               WeatherCard：今天穿什么卡片（渲染 provider 的 weather / advice）
test/auth_repository_test.dart              AuthRepository 登录与令牌持久化用例
test/family_test.dart                       模型解析与仓库 MockClient 用例（含 addEvent / updateFamily / fetchWeatherToday）
test/widget_test.dart                       登录页、本机已存令牌、退出登录、侧边栏导航、新建家庭、首屏、写事件、提醒开关、天气卡片、错误态
```

数据只从 provider 读取，本端不存也不计算规则；账号体系走身份云 qtcloud-auth（密码模式登录换 access_token，参考 qtclass studio），令牌存本机（localStorage），账号事实源不在端位也不在 provider。当前用 `FutureBuilder` 管理异步状态，没有独立的 states 模块。

## 依赖

运行时依赖：`flutter`（`uses-material-design: true`）与 `http ^1.6.0`（访问 provider）、`shared_preferences ^2.5.6`（令牌存本机，Web 落 localStorage）；开发依赖 `flutter_test`、`flutter_lints`，lint 集为 `package:flutter_lints/flutter.yaml`。

Web 构建用 `--no-web-resources-cdn`：canvaskit 从自家 CDN 取（默认从 gstatic 拉，国内不稳），见 `.github/workflows/deploy-studio.yml`。

原 `lib/data`、`lib/asset`、`lib/meta` 三块及其依赖（`flutter_bloc`、`equatable`、`path`、`yaml`、`toml`、`intl`）已随块删除；`http` 在 `alpha.1` 按需加回，其余待用到再加，见 [CHANGELOG](../CHANGELOG.md)。

## 归档业务层

`data/archive/platform/qtfounder/studio/` 保存归档的 bloc / models / repositories / screens / services / config。它们是历史参考，不是当前运行代码；文档不把其中的类当作现有 API。

## 重设约束

- 定位是家庭记忆：记住家里东西放在哪、快递到没到，家人共用。界面从这三个问题出发，不从旧的资产 / 标注 / 契约结构出发。
- 在 `lib/` 下按模块分层（models / repos / screens，需要时再加 states），先定数据层再接页面，不把归档代码整块搬回。
- 依赖按实际需要加回，不加未被引用的包。
