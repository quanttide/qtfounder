# Changelog

studio 的版本记录，仓库级版本见 [仓库 CHANGELOG](../../CHANGELOG.md)。

## [0.1.0-alpha.8] - 2026-12-26

侧边栏导航与「今天穿什么」子页。

### Added

- `lib/screens/workspace_shell.dart`：工作台外壳（照 qtclass studio 的 WorkspaceShell 惯例）——固定侧边栏（宽 220 / 窄屏 76 图标栏）+ 内容区 `IndexedStack`；分组「家庭」两项：家庭记忆 / 今天穿什么；底部账号「退出登录」
- `lib/screens/weather_screen.dart`：今天穿什么子页（调 `fetchWeatherToday`，可刷新）
- `lib/widgets/weather_card.dart` / `lib/widgets/section_card.dart`：首屏与天气页共用卡片（从 home_screen 抽出）
- 测试：侧边栏导航（切到天气页 / 返回）；widget 用例 23 passed

### Changed

- `lib/main.dart`：已登录进 `WorkspaceShell`（不再直接 HomeScreen）
- `lib/screens/home_screen.dart`：AppBar 去掉退出图标（退出登录移到侧边栏底部），`authorization_required` 错误态仍可「重新登录」；天气卡片改用共享 `WeatherCard` / `SectionCard`
- `pubspec.yaml`：版本 0.1.0-alpha.7 → 0.1.0-alpha.8

## [0.1.0-alpha.7] - 2026-12-26

没有家庭时可新建家庭。

### Added

- `FamilyRepository.createFamily` / `FamilySource.createFamily`：`POST /family/families`（`{"name": ...}`），失败走统一错误体转 `ProviderException`
- `lib/screens/home_screen.dart`：空家庭态改成「还没有家庭 / 新建家庭」（弹窗输入家庭名）→ 调 `createFamily` 后按新 id 重新加载首屏；失败 SnackBar 提示
- 测试：widget 补「没有家庭时新建家庭并进入首屏」；仓库补 `createFamily` 用例（22 passed）

### Changed

- `pubspec.yaml`：版本 0.1.0-alpha.6 → 0.1.0-alpha.7

## [0.1.0-alpha.6] - 2026-12-26

令牌存键换新，确保登录页到位。

### Changed

- `lib/token_store.dart`：本机存储键 `qtfounder_api_token` → `qtfounder_token`（照 qtclass `qtclass_token` 惯例）；不复用 alpha.4 粘贴令牌的旧键，避免浏览器里旧的个人访问令牌绕过登录页
- `pubspec.yaml`：版本 0.1.0-alpha.5 → 0.1.0-alpha.6

## [0.1.0-alpha.5] - 2026-12-26

接入 qtcloud-auth 账号系统（登录代替粘贴令牌）。

### Added

- `lib/repos/auth_repository.dart`：`AuthRepository` 走身份云 OAuth 密码模式（`POST {authBase}/oauth/token`，`grant_type=password`）换 `access_token` 并存本机；`AuthException` 按 `error_description` / `invalid_grant` 给中文文案
- `lib/screens/login_screen.dart`：全屏账号登录页（手机号或用户名 + 密码），登录成功回调令牌，失败在页内展示错误
- `lib/config.dart`：新增 `authBaseUrl`（`QTFOUNDER_AUTH_API_URL` 可覆盖，默认 `https://api.quanttide.com/qtcloud-auth`）与 `normalizedAuthBaseUrl`
- 测试：新增 `test/auth_repository_test.dart`（登录表单与落盘、无效凭据文案、非 JSON 错误兜底、缺 access_token、logout）；widget 改登录 / 已存令牌 / 退出登录用例（20 passed）

### Changed

- `lib/main.dart`：移除 `TokenPage`，未登录展示 `LoginScreen`；登录写入令牌、退出登录清本机令牌回到登录页（参考 qtclass studio 的账号接入与 `AuthApi` 口径）
- `lib/screens/home_screen.dart`：首屏出口「更换令牌」改「退出登录」，`authorization_required` 错误态按钮改「重新登录」
- `pubspec.yaml`：版本 0.1.0-alpha.4 → 0.1.0-alpha.5

## [0.1.0-alpha.4] - 2026-12-26

粘贴令牌与线上站点。

### Added

- `lib/token_store.dart`：`TokenStore` 抽象 + `PrefsTokenStore`（shared_preferences，Web 落 localStorage）+ `MemoryTokenStore`（测试）
- `lib/main.dart`：`TokenPage` 粘贴个人访问令牌页（只存本机，不随构建产物下发）；首屏 AppBar「更换令牌」与 `authorization_required` 错误态回到令牌页
- `.github/workflows/deploy-studio.yml`：`studio/*` tag 触发，Flutter Web 构建（`--no-web-resources-cdn`，canvaskit 走自家 CDN）→ OSS 桶 `qtfounder-studio`（全量 no-cache）→ 刷新 CDN `studio.founder.quanttide.com`
- `web/index.html` / `web/manifest.json`：标题与描述改为「量潮创始人 Studio」

### Changed

- `lib/config.dart`：新增 `AppConfig.withToken`；令牌不再必须 `--dart-define=QTFOUNDER_API_TOKEN`（仍可作默认）
- `lib/screens/home_screen.dart`：`HomeScreen` 新增可选 `onSignOut`
- `pubspec.yaml`：依赖加 `shared_preferences ^2.5.6`；版本 0.1.0-alpha.3 → 0.1.0-alpha.4
- 测试：widget 补粘贴令牌 / 本机已存令牌 / 更换令牌用例（15 passed）

## [0.1.0-alpha.3] - 2026-12-25

天气卡片与提醒开关。

### Added

- `lib/models/weather.dart`：WeatherDaily / WeatherAdvice / WeatherSnapshot 对齐 provider `GET /weather/today`
- `FamilyRepository.fetchWeatherToday` 与 `updateFamily`（PUT 部分更新提醒开关）
- `lib/screens/home_screen.dart`：「今天穿什么」卡片渲染 `weather` / `advice`（含 stale 标记、依据与模板文案）；提醒区三个开关（`remindDeadline` / `remindLocation` / `remindWeather`）切换后 PUT 保存；天气失败不拖垮家庭首屏
- 测试：仓库补天气读取与提醒更新用例；widget 补天气卡片与提醒切换用例

### Changed

- `pubspec.yaml`：版本 0.1.0-alpha.2 → 0.1.0-alpha.3

## [0.1.0-alpha.2] - 2026-12-25

首屏家庭记忆与写事件。

### Added

- `lib/screens/home_screen.dart`：首屏展示家人 / 东西放在哪 / 快递与动态；支持多家庭切换、刷新、记一条事件，错误态可重试；替换 `family_list_screen.dart`
- `FamilyRepository.addEvent`：`POST /family/families/{id}/events`（带 `Authorization`，可选 `actor` / `source`），返回 provider 补全时间后的事件
- 测试：family 仓库补 addEvent 用例；widget 用例改首屏（家人 / 收纳 / 动态）并新增「记一条」写入用例

### Changed

- `pubspec.yaml`：版本 0.1.0-alpha.1 → 0.1.0-alpha.2

## [0.1.0-alpha.1] - 2026-12-25

连上 provider 的家庭与事件数据层。

### Added

- `lib/config.dart`：线上 provider 基址默认 FC 触发器 `https://qtfounder-prod-hwqnwikxtn.cn-hangzhou.fcapp.run`，`--dart-define=QTFOUNDER_API_BASE_URL` 可覆盖；访问令牌用 `--dart-define=QTFOUNDER_API_TOKEN`（个人访问令牌，交互登录后置）
- `lib/models/family.dart`：Family / FamilyEvent 对齐 provider `/family` 字段（remindDeadline / remindLocation / remindWeather）
- `lib/repos/family_repository.dart`：`FamilyRepository`（fetchFamilies / fetchEvents）、`FamilySource` 抽象与 `ProviderException`，按 provider 统一错误体换算
- `lib/screens/family_list_screen.dart`：读 `/family/families` 列出家庭（加载 / 空 / 错误与重试），显示成员与提醒开关
- `lib/main.dart`：无令牌页说明 `--dart-define` 用法；带令牌进家庭列表
- 测试：`test/family_test.dart`（模型解析、仓库 MockClient、错误体）与 `test/widget_test.dart`（无令牌 / 家庭列表 / 错误态）；`flutter analyze / test / build web` 全过

### Changed

- `pubspec.yaml`：依赖加回 `http ^1.6.0`，版本 0.0.3 → 0.1.0-alpha.1

## [0.0.3] - 2026-12-21 - 2026-12-21

三块旧职能已清，端位待按家庭记忆重设。

### Removed

- `lib/asset`（资产抽查）、`lib/data`（标注规则设计）、`lib/meta`（契约元数据）三块整体删除：均按 fiction / memory 旧架构建，该架构已废（见 [路线图](ROADMAP.md) 2026-11-04 的作废记录）；连同 models、screens、cubits、repositories 与 `test/asset/`、`test/data/` 全部测试
- `lib/main.dart` 的导航栏壳与命名路由 `/data`、`/assets`、`IndexedStack` 双页：入口收为一页现状说明
- `assets/contracts/fiction.yaml`、`memory.yaml`：运行时不读取，随三块一并删除
- `pubspec.yaml` 中只服务这三块的依赖：`flutter_bloc`、`equatable`、`path`、`yaml`、`toml`、`http`、`intl`、`cupertino_icons`；`flutter:` 段的 `assets/contracts/` 声明同步移除
- `doc/asset.md`、`doc/data.md`、`doc/data-sources.md`、`doc/planned-ui.md`：描述已删除的实现与旧契约

### Changed

- qtfounder 定位收敛为「家庭记忆」，studio 端位待按新定位重设；`lib/main.dart` 只留一页说明现状，不预设新界面

## [0.0.2] - 2026-10-29

### Added

- `lib/data/` 改为标注规则设计工具：规则列表与编辑器（规则名、标签集——每格机器名/显示名/定义/正例/反例、批次），试标 3 段真样本验规则（不落盘），保存规则与导出任务包；与 CLI `qtfounder data` 共用 XDG 存储（`QTFOUNDER_DATA` → `$XDG_DATA_HOME/qtfounder` → `~/.local/share/qtfounder`），校验与 CLI 同一把尺子
- 新增 `DataStore`（规则与任务包读写）、`RulesCubit`（列表）、`EditorCubit`（草稿/试标/保存/导出）；`DataStore.rootFrom` 纯函数钉住三级解析

### Changed

- `JournalRepository` 只读：去掉标注落盘（`save`），标注结果由标注端产出，经 `qtfounder data result import` 进存储；模块文档与架构、规划、路线图、README 同步改说法
- 原段落标注流（`DataCubit`、标签页、保存页）与 `AnnotateLabel` 四类硬编码标签移除：标签集从规则读，不再写死在代码里

## [0.0.1] - 2026-10-29

首版：骨架入口 + 导航栏 + 资产抽查与数据标注两个模块。

### Added

- 导航栏与路由：`lib/main.dart` 为应用壳——左侧导航栏（`数据`、`资产`），命名路由 `/data`、`/assets`，内容区 `IndexedStack` 切换，来回切不丢批次状态
- `lib/data/` 数据标注模块（journal 段落）：`JournalRepository` 解析仓库根，递归扫 `data/journal/**/*.md`，按空行与 `---` 切段（纯标题段丢弃），段 id 为「相对路径#段号」；批次随机抽 20 段，逐段贴「事实 / 感受 / 需要 / 行动」四类标签或跳过；栈空进保存页过一遍后落盘 `.annotations/journal.jsonl`（JSON Lines，追加不覆盖）
- `lib/asset/` 资产抽查模块（bloc 架构）：扫描 quanttide-founder 的文档与代码（`.md` 与常见代码后缀，跳过 `.git`、`build`、`node_modules`、`target` 等目录），批次卡片流决策保留或删除；删除的移入仓库根 `.trash/`，保留相对路径，重名加时间戳前缀，优先 `rename`、跨设备回退复制校验。仓库根默认从当前目录向上解析，可用 `--dart-define=QTFOUNDER_ROOT` 指定
- 模块文档 `doc/data.md` 与 `doc/asset.md`：切段与扫描规则、标签集、状态机、结果格式与边界

### Changed

- README、ROADMAP、架构与索引文档按当前结构重写；归档 models/screens 的设计合并到 `doc/data-sources.md` 与 `doc/planned-ui.md`

### Removed

- review 代码清空：`packages/review_tool/`、`lib/review/`、相关测试与 `doc/review.md` 移除，`pubspec.yaml` 去掉 `review_tool` 依赖
- 业务代码（bloc / models / repositories / screens / services / config）与测试归档至 `data/archive/platform/qtfounder/studio/`
- 过期设计文档 `doc/models/`、`doc/screens/`、`navigation.md`、`router.md`
