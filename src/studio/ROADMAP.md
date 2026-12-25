# Studio 路线图

家庭记忆的 Flutter 桌面端：驻留、多步、能看全进程。数据与计算一律来自 provider，本端只管展示与操作，不各存一份计算。

## 当前状态（2026-12-26，`studio/v0.1.0-alpha.8`）

- [x] 接上 provider（`alpha.1`）：`lib/config.dart`（`QTFOUNDER_API_BASE_URL` / `QTFOUNDER_API_TOKEN`）、`lib/models`（Family / FamilyEvent）、`lib/repos/family_repository.dart`（fetchFamilies / fetchEvents + ProviderException）；`flutter analyze / test / build web` 全过
- [x] 首屏家庭记忆（`alpha.2`）：`lib/screens/home_screen.dart` 回答家人 / 东西放在哪 / 快递与动态，支持切换家庭、刷新、记一条事件（仓库补 `addEvent`）；`flutter analyze / test / build web` 全过
- [x] 天气与提醒展示（`alpha.3`）：HomeScreen 加「今天穿什么」卡片（渲染 provider `/weather/today` 的 `weather` / `advice`，含 stale 标记）；提醒区三个开关经 `updateFamily` PUT 保存；仓库补 `fetchWeatherToday` / `updateFamily`；`flutter analyze / test / build web` 全过
- [x] 页面粘贴令牌与线上站点（`alpha.4`）：`lib/token_store.dart` + `TokenPage`，令牌只存本机浏览器、不随产物下发；`deploy-studio.yml`（`studio/*` tag → Flutter Web → OSS `qtfounder-studio` → CDN `studio.founder.quanttide.com`，canvaskit 走自家 CDN）；`flutter analyze / test / build web` 全过
- [x] qtcloud-auth 账号登录（`alpha.5`）：`lib/repos/auth_repository.dart`（OAuth 密码模式 `/oauth/token`）与 `lib/screens/login_screen.dart`；登录换 access_token 存本机、退出清本机；`QTFOUNDER_AUTH_API_URL` 可覆盖身份云基址（默认 `https://api.quanttide.com/qtcloud-auth`）；`flutter analyze / test / build web` 全过
- [x] 新建家庭入口（`alpha.7`）：空家庭态「还没有家庭 → 新建家庭」弹窗，`FamilyRepository.createFamily`（`POST /family/families`）后重新加载首屏；`flutter analyze / test / build web` 全过
- [x] 侧边栏导航（`alpha.8`）：`WorkspaceShell`（固定侧边栏 + IndexedStack；家庭记忆 / 今天穿什么两项；底部退出登录）与 `WeatherScreen`；共享 `WeatherCard` / `SectionCard`；`flutter analyze / test / build web` 全过
- [x] 旧三块已清：`lib/asset`、`lib/data`、`lib/meta` 与它们的路由、测试、专用依赖、`assets/contracts/` 契约一并删除（2026-12-21）

## 版本计划

当前：`studio/v0.1.0-alpha.8`（0.1.0 预发布系列已开）
目标正式版：`studio/v0.1.0`——家庭记忆桌面端首个正式版（接 provider，含天气与穿衣提醒展示）

| 版本 | 范围 | 对应 TODO / 门禁 |
|------|------|------------------|
| `studio/v0.1.0-alpha.1`（已发） | 接上 provider | 账号/配置注入、Family / Event 模型与 repository、读 `/family/families` 与事件 |
| `studio/v0.1.0-alpha.2`（已发） | 首屏家庭记忆 | HomeScreen（家人 / 东西放在哪 / 快递与动态）、写事件、错误口径展示 |
| `studio/v0.1.0-alpha.3`（已发） | 天气与提醒展示 | 天气卡片渲染 provider 的 `weather` / `advice`、`remindDeadline` / `remindLocation` / `remindWeather` 开关（PUT 保存）；不接大模型、不生成文案 |
| `studio/v0.1.0-alpha.4`（已发） | 粘贴令牌与线上站点 | 令牌由用户在页面粘贴、存浏览器 localStorage（不再编译期注入）；`deploy-studio.yml` + OSS `qtfounder-studio` + CDN `studio.founder.quanttide.com` |
| `studio/v0.1.0-alpha.5`（已发） | qtcloud-auth 账号系统 | 登录页（用户名/手机号 + 密码）走身份云 `/oauth/token` 密码模式换 access_token；access_token 存本机（localStorage）、退出清除；参考 qtclass studio 接入方式 |
| `studio/v0.1.0-alpha.6`（已发） | 令牌存键换新 | 本机键 `qtfounder_api_token` → `qtfounder_token`，不复用旧粘贴令牌键，确保登录页到位 |
| `studio/v0.1.0-alpha.7`（已发） | 新建家庭入口 | 空家庭态「新建家庭」弹窗 → `POST /family/families` 后重新加载首屏 |
| `studio/v0.1.0-alpha.8`（已发） | 侧边栏导航 | `WorkspaceShell`（侧边栏 + IndexedStack：家庭记忆 / 今天穿什么；底部退出登录）、`WeatherScreen`、共享 `WeatherCard` / `SectionCard` |
| `studio/v0.1.0-beta.1` | 接口冻结 | 与 provider beta 对齐联调，只修问题 |
| `studio/v0.1.0-rc.1` | 功能冻结 | 只修 bug，走完验收（`flutter analyze/test/build web` + 端到端） |
| `studio/v0.1.0` | 正式版 | 去掉后缀，需人类决定发版；验收全过 |

约定：
- 每版按 `studio/v*` 发 tag，版本号同步 `pubspec.yaml`、`src/studio/CHANGELOG.md` 与仓库 CHANGELOG。
- 决策（2026-12-25）：令牌用个人访问令牌经 `--dart-define=QTFOUNDER_API_TOKEN` 注入（交互登录后置）；provider 基址默认线上 FC 触发器，`--dart-define=QTFOUNDER_API_BASE_URL` 覆盖。
- 决策（2026-12-26）：令牌改为页面上粘贴个人访问令牌、存本机浏览器（shared_preferences/localStorage），`--dart-define=QTFOUNDER_API_TOKEN` 降为可选默认；线上站点 `studio.founder.quanttide.com`（OSS `qtfounder-studio` + CDN + LE 证书）；交互登录仍后置。
- 决策（2026-12-26，`alpha.5` 起取代上条）：改接入 qtcloud-auth 账号系统——登录走 `/oauth/token` 密码模式换 access_token（参考 qtclass studio），不再由用户粘贴个人访问令牌；令牌仍存本机（localStorage）、退出清除；`--dart-define=QTFOUNDER_API_TOKEN` 仅作本地联调默认值。
- `v0.0.3` 到 `v0.1.0` 之间不设中间正式版；清理期结束后直接走 0.1.0 预发布线。
- 预发布阶段按 alpha → beta → rc → 正式晋级；正式版由人拍板。

## 阶段一：接上 provider（家庭记忆）

- [x] 定账号与配置：provider 基址默认线上 FC 触发器、`--dart-define=QTFOUNDER_API_BASE_URL` 覆盖；账号登录走身份云（`QTFOUNDER_AUTH_API_URL` 可覆盖，默认 `https://api.quanttide.com/qtcloud-auth`）（`alpha.5` 定形）
- [x] 数据层：Family / FamilyEvent 模型与 `FamilyRepository`（fetchFamilies / fetchEvents，统一错误体转 ProviderException），字段对齐 provider `/family`（不复用归档代码，不沿用 fiction / memory 契约）（`alpha.1` 完成）
- [x] 首屏：一家人看得懂的入口，回答「东西放在哪 / 快递到没到 / 家人共用」，不按工程概念分栏（`alpha.2` 完成）
- [x] 本地验证：`flutter analyze && flutter test && flutter build web` 全过（`alpha.1`）
- [ ] 端到端：连线上 provider 读 `/family/families` 并写一条事件（`alpha.2`）
- [ ] 线上验收：`https://studio.founder.quanttide.com/` 账号登录后能读家庭与天气、写一条事件（`alpha.5`，待人工验收）
- [ ] 线上验收：空家庭时新建家庭（`alpha.7`），登录后能进首屏；已知 provider 线上仍为内存存储，重部署会丢，持久化待拍板

## 阶段二：天气与穿衣提醒

- [x] 天气卡片：展示 provider 当日天气与穿衣建议（同一 `GET /weather/today`），不在 studio 调上游天气 API、不在本地算规则（`alpha.3` 完成）
- [x] 文案与模型口径：第一版不接大模型；天气与穿衣建议由 provider 规则计算并以模板文案返回，studio 只渲染结构化的 `weather` / `advice` 字段，不生成文案（`alpha.3` 完成）
- [x] 提醒配置与展示：`remindDeadline` / `remindLocation` / `remindWeather` 开关（Family 字段已有），`updateFamily` PUT 保存，发送由 provider / 通道决定（`alpha.3` 完成）
- [x] 桌面端是否承接本机通知：第一版只做页面展示（provider 侧已拍板），本机通知后置

## 不做

- 不本地存一份家庭 / 天气数据，不算穿衣规则
- 不在 studio 接大模型或生成穿衣文案（统一由 provider 规则 + 模板给）
- 不搬回归档代码，不按旧资产 / 标注 / 契约结构重建
- 不先把旧功能复刻出来，先把家庭记忆的真实链路跑通

## 待拍板

无（2026-12-26 已定：账号登录走 qtcloud-auth `/oauth/token` 密码模式（参考 qtclass），access_token 存本机 localStorage；线上站点 `studio.founder.quanttide.com`；provider 基址默认线上 FC 触发器、`QTFOUNDER_API_BASE_URL` 可覆盖；天气归属 provider、提醒第一版页面展示）

## 验收

- 桌面端连上 provider，不敲命令行也能完成 lite 能做的那件事（见仓根 ROADMAP）
- 天气卡片与 lite 同接口同结果
- 不依赖本地手写数据即可展示家庭档案与事件

## 已知偏差

- 归档业务代码 `data/archive/platform/qtfounder/studio/` 仍留在父仓，仅作历史参考，不作为重建依据
