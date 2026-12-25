# Changelog

## [Unreleased]

### 修复

- 链接指向：`src/cli/docs/dev-guide/index.md` 的实现任务清单改指 `../../ROADMAP.md`（原 `../ROADMAP.md` 落在 docs/），`src/cli/skills/code-reflect/SKILL.md` 的路线图维护手册链接按实际层级改到 `docs/handbook/work/roadmap-maintenance.md`
### Removed / Changed

- 端位收缩一轮（site 0.1.0-beta.3、studio 0.0.3、cli 0.1.1-alpha.1）：site 删三份创作数据与 29 篇正文、改成一页公开信息；studio 清 `lib/asset`／`lib/data`／`lib/meta` 三块旧职能与专用依赖、只留入口；cli 补回六条随发 Skill（`de3a3b7` 误删 `src/cli/skills/` 导致 8 条安装/检查用例长红）、`build.rs` 改为零 Skill 硬失败、README 清九处死链
### Added

- 仓根加 `pyproject.toml` 与 `tests/`：用 pytest 做端到端测试（65 条），黑盒跑 CLI 八组命令与 provider 的探活、发版验收、家庭记忆 REST（含快照重启）；每条用例隔离 `QTFOUNDER_DATA`／`XDG_DATA_HOME`／`HOME`，provider 起在随机端口，git 用例只改临时仓；`verify.yml` 加 `e2e` job（Rust + Go + Python），`pyproject.toml` 与 `tests/**` 进触发路径

- qtfounder-provider 0.1.0-alpha.11：默认天气地点改滁州（`32.3219, 118.2978`）——config 默认与 terraform FC 环境同步；天气缓存按地点隔离（换地点强制重取、旧城市 stale 不冒充）
- qtfounder-studio 0.1.0-alpha.8：侧边栏导航与今天穿什么子页——`WorkspaceShell`（固定侧边栏 + IndexedStack：家庭记忆 / 今天穿什么；底部退出登录，照 qtclass studio 惯例）、`WeatherScreen`、共享 `WeatherCard` / `SectionCard`；`flutter analyze/test/build web` 全过（23 passed）
- qtfounder-provider 0.1.0-alpha.10：家庭与天气快照落 OSS（quanttide-core 规范）——引入 `quanttide-core-toolkit/packages/go v0.1.0-alpha.6`（`storage` + `storage/oss`、`config.Env`、`httpx` 删本地 WriteJSON）；`QTFOUNDER_STORE=oss` 落私有桶 `qtfounder-provider`（`families.json` / `weather.json`），`file` 给本地、`memory` 兜底；移除 `QTFOUNDER_FAMILY_STORE` / `QTFOUNDER_WEATHER_STORE`；terraform 加桶与 FC 环境变量；`go build/vet/test` 与 pytest 全过
- qtfounder-studio 0.1.0-alpha.7：没有家庭时可新建家庭——空家庭态「新建家庭」弹窗，`FamilyRepository.createFamily`（`POST /family/families`）后重新加载首屏；`flutter analyze/test/build web` 全过（22 passed）
- qtfounder-studio 0.1.0-alpha.6：令牌本机存键 `qtfounder_api_token` → `qtfounder_token`（不复用粘贴令牌旧键，避免绕过登录页）
- qtfounder-studio 0.1.0-alpha.5：接入 qtcloud-auth 账号系统（参考 qtclass studio）——`AuthRepository` 走身份云 `/oauth/token` 密码模式（`grant_type=password`）换 access_token 存本机（localStorage）、`LoginScreen` 登录页、退出登录清本机；`QTFOUNDER_AUTH_API_URL` 默认 `https://api.quanttide.com/qtcloud-auth`；`flutter analyze/test/build web` 全过（20 passed）
- qtfounder-studio 0.1.0-alpha.4：页面粘贴令牌与线上站点——`TokenPage` + `lib/token_store.dart`（shared_preferences，Web 落 localStorage，令牌不随产物下发）、`AppConfig.withToken`、首屏「更换令牌」；新增 `deploy-studio.yml`（`studio/*` tag → Flutter Web `--no-web-resources-cdn` → OSS `qtfounder-studio` 全量 no-cache → CDN `studio.founder.quanttide.com`，私有回源 + LE 证书 + DNS CNAME）；`web/` 标题改「量潮创始人 Studio」；`flutter analyze/test/build web` 全过（15 passed）
- qtfounder-provider 0.1.0-alpha.9：身份回查偶发 502 加固——`authn.UserInfo` 的 `ErrUpstream` 重试从一次（100ms）改为最多 3 次尝试（退避 100ms / 300ms），凭据类错误不重试；补 `internal/authn` 单测
- qtfounder-provider 0.1.0-alpha.8：修复身份回查瞬时上游故障导致 502——新增 `internal/authn` 对 `ErrUpstream` 重试一次（401 不重试）；移除临时诊断端点 `/healthz/deps`；`TestTimerRefresh` 日期改按上海当天
- qtfounder-studio 0.1.0-alpha.3：天气卡片与提醒开关——`models/weather.dart`、`fetchWeatherToday` / `updateFamily`，HomeScreen「今天穿什么」渲染 provider `weather`/`advice`（含 stale），三个提醒开关 PUT 保存；`flutter analyze/test/build web` 全过
- qtfounder-studio 0.1.0-alpha.2：首屏家庭记忆——HomeScreen（家人 / 东西放在哪 / 快递与动态）、多家庭切换与刷新、`FamilyRepository.addEvent` 记一条事件；`flutter analyze/test/build web` 全过
- qtfounder-studio 0.1.0-alpha.1：接上 provider 家庭与事件数据层——`lib/config.dart`（dart-define 基址/令牌）、Family/Event 模型与 `FamilyRepository`（统一错误体）、家庭列表页；`flutter analyze/test/build web` 全过
- qtfounder-provider 0.1.0-alpha.7：每日计算与提醒开关——FC 加 timer 触发器 `weather-daily`（每小时 `weather-refresh`，自定义运行时由 `TimerRefresh` 识别并按天缓存刷新）；Family 加 `remindWeather` 开关
- qtfounder-provider 0.1.0-alpha.6：每日天气与穿衣提醒接口——provider 新增 `internal/weather`（Open-Meteo 免密钥取当日指标 + 规则穿衣建议 + 按天缓存 + stale 回退）与需身份的 `GET /weather/today`；天气归属 provider、数据源 Open-Meteo、默认上海、提醒第一版只做接口给端位展示
- qtfounder-provider 0.1.0-alpha.5：`/family/*` 全部接入身份云鉴权（`RequireAuth` 先回查 `qtcloud-auth`，匿名不可再读写家庭数据）；仓根 e2e 启本地身份云 mock
- qtfounder-provider 0.1.0-alpha.3 与 qtfounder-lite 0.1.0-alpha.7：家庭记忆落成两端——provider 新增 `internal/family`（家庭与事件 REST、内存存储 + 可选 JSON 快照、并发测试）；lite 把设计原型做成快递 / 收纳 / 我的三页 tabBar（含类型化样例数据、配色令牌、自绘 tabBar 图标）
- `STATUS.md` / `README.md` / `CONTRIBUTING.md` / `AGENTS.md` / `ROADMAP.md` 的 provider 备注纠正：清的是旧 fiction/memory 代码，端位保留让位新需求

### Added

- qtfounder-provider 0.1.0-alpha.1／alpha.2：发版改 `provider/v*` tag 触发并加质量门禁，加 `GET /version` 作上线验收口；随后清空旧架构——`/chapters`、`/chapters/{id}`、`/memory` 与自签 RS256 JWT 鉴权整套退役，改由 `GET /me` 回查身份云 `qtcloud-auth` 担当账号体系
- 仓根新增 `ROADMAP.md`：qtfounder 重新定位的整体计划——五个端位各对一个参照物（cli 对 Hermes 的 CLI、studio 对桌面端、provider 对共用后台计算、lite 对微信飞书对话接口、site 只展示公开信息），分四阶段；各端任务仍在 `src/<端>/ROADMAP.md`；原 `docs/dev-guide/roadmap.md` 删除，内容并入仓根

- qtfounder-lite 发布加固（`lite/v0.1.0-alpha.5`）：产物全量 `no-cache`（文件名无 hash，长缓存会把旧代码钉在浏览器里一年，首屏因此一直打到旧 provider）、桶补静态托管兜底、标题改「量潮创始人 lite」

- qtfounder-lite 改纯静态（`lite/v0.1.0-alpha.4`）：待办写进 `src/lite/src/data/todos.ts`、每条带完整说明，撤掉 provider 接入与首页另两个列表——更新＝改文件推 tag，不再依赖服务端

- qtfounder-lite 首页「待办」区（`lite/v0.1.0-alpha.3`）：provider 曾新增 `GET /todos` 读数据源 `TODO.md`，lite 首页顶上直出待办清单——`lite/v0.1.0-alpha.4` 改纯静态后该端点与配套改动一并撤除，待办改在 `src/lite/src/data/todos.ts` 里维护

### Changed

- 文档站移到仓根 `docs/`：`deploy-cli-docs.yml` 改名 `deploy-docs.yml`，构建目录由 `src/cli/docs/` 改到 `docs/`，发布前缀 `/qtfounder-cli/` 改 `/qtfounder/`；补 `docs/myst.yml`（导航）与 `docs/README.md`（落地页）

- qtfounder-lite 首页改版（`lite/v0.1.0-alpha.6`）：「待办」改名「想法」并拆成「想法」「目标」两块——`data/todos.ts` 删除，新建 `data/ideas.ts`（念头）与 `data/goals.ts`（要达成的状态，`done` 划掉）各管一块；条目清到 1 条，任务与心情、进度快照不留，首页与样式重写

- `CONTRIBUTING.md`：新增「API 兼容约定（自 `cli/v0.1.0` 起）」——命令面、输出面、退出码、落盘格式、契约文件五面冻结；破坏 bump minor、兼容 bump patch、废弃不删、JSON 只增不删、阈值属配置不属 API
- CHANGELOG 拆分：`cli/v0.0.1` 至 `cli/v0.0.3` 三个版本段移至 `src/cli/CHANGELOG.md`，与 `src/site/CHANGELOG.md` 的模块化约定一致；本文件只留仓库级版本，模块版本按 `<模块>/CHANGELOG.md` 维护（studio 自 0.0.1 起版，记录见 `src/studio/CHANGELOG.md`）
- 数据源同步：主仓库子模块 `assets/memory` → `assets/context` → `data/context`、`quanttide-founder` 组织迁至 `quanttide`；文档路径示例、部署 workflow 的数据源仓库引用与官网链接同步（环境变量名 `QTFOUNDER_MEMORY_PATH` 与运行时目录 `data/memory` 保持不变）

## [0.1.0] - 2026-08-14

结构类变更：仓库从纯官网仓库重构为"官网（`src/site`）+ CLI 工具（`src/cli`）"双模块结构。

### Added

- CLI 工具 `qtfounder-cli`：`health` 子命令（check / track / history / profile），基于 git commit 历史与 LLM 情绪维度抽取
- OSS 部署工作流（deploy.yml，IaC for qtfounder-site）
- CLI 路线图（`src/cli/ROADMAP.md`）
- 官网设计文档重写（`src/site/docs/index.md`）：从"作品集"转向"创作现场"——创作流时间线、创作域矩阵、改稿轨迹

### Changed

- 仓库结构：所有代码移入 `src/site`，新增 `src/cli`（site/v0.0.1 起）
- `quanttide-agent` 依赖从本地路径改为 crates.io（v0.1.1）
- 官网 CHANGELOG 移至 `src/site/CHANGELOG.md`，并移除过时 v0.0.2 条目

### Removed

- 官网 CHANGELOG 中的 v0.0.2 条目（历史归位到本文件）

## [0.0.2] - 2026-06-27

### Added

- 第二大脑介绍页面（/brain）
- React Router 路由配置

## [0.0.1] - 2025-07-13

### Added

- 首页：Hero、关于、最近作品展示
- 作品列表页 `/works`：全部/改稿筛选
- 作品详情页 `/works/fiction/drafts/:slug`：展示改稿原文
- 路由系统（react-router-dom）
- 14 篇职场言情改稿作品上线
