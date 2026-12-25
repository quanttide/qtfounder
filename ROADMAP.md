# ROADMAP

量潮创始人平台（qtfounder）路线图：重新定位后的整体计划，写在仓根。状态报告见 [STATUS.md](STATUS.md)，各端自己的任务按各端惯例放在 `src/<端>/ROADMAP.md`。

## 当前主线：家庭记忆（2026-12-21 定）

本仓现在只做一件事：**家庭记忆**——记住家里东西放在哪、快递到没到，家人共用。

- `src/lite/` 是用户入口（快递 / 收纳 / 我的三页，手机上看）；
- `src/provider/` 是数据与提醒（`/family` 的家庭与事件接口，账号回查身份云 `qtcloud-auth`）。

**其余端位功能一律算过时**，不再往上盖东西、只做清理：`src/site/` 的创作数据（`data/works.ts`、`streams.ts`、`activities.ts`）、`src/studio/` 的三职能（`lib/asset`、`lib/data`、`lib/meta`）、`src/cli/` 的本地计算能力（能力已迁 `qtcloud-*`，壳留住）。下面的「五个端位」与阶段计划是定位期的规划稿，作为历史保留，不再按它派活。

## 定位：五个端位，各对一个参照物

参照物是 Hermes 的分法（2026-12-16 在本机 `~/.hermes/hermes-agent` 逐个核过：CLI 在 `hermes_cli/`，桌面端在 `apps/desktop/`（Electron），对话接口在 `gateway/` 的平台适配器，含 weixin、feishu、wecom）。Hermes 的 `providers/` 是模型供应商目录，与下面说的「共用后台计算」不是一回事，别照那个目录理解 provider。

| 端位 | 参照物 | 干什么 | 端位路线图 |
|---|---|---|---|
| `src/cli/` | Hermes 的 CLI | 终端入口：一次动作一条命令，出报告、给退出码 | [src/cli/ROADMAP.md](src/cli/ROADMAP.md) |
| `src/studio/` | Hermes 的桌面端 | 桌面客户端：多步工作驻留的界面 | [src/studio/ROADMAP.md](src/studio/ROADMAP.md) |
| `src/provider/` | Hermes 的共用后台计算 | 服务端：模型调用与共用计算，四个端位都往这里取 | [src/provider/ROADMAP.md](src/provider/ROADMAP.md) |
| `src/lite/` | Hermes 接微信、飞书的对话接口 | 对话式入口：随手记、随手看 | 未立 |
| `src/site/` | 无对应 | 对外展示公开信息，不承载加工 | 未立 |

三条边界：加工只在 provider，端位不各存一份计算；要登录、要写的功能不上 site；同一个动作 cli 与 lite 都能做，差的只是形态——命令行敲一次，对话里说一句。

端位之外的能力走向不变：新能力默认不落本仓，归领域 `qtcloud-*`（`meta`、`code`、`language`、`docs`、`think`、`asset` 已经迁出）。**cli 是端位不是能力集合**——能力往外迁，壳留住。

## 现状（2026-12-16）

| 端位 | 手上有什么 | 与新定位的差 |
|---|---|---|
| `src/cli/` | Rust，八组命令（agent、audit、data、design、execute、git、infra、product），`cli/v0.1.0` | 差在能力继续外迁，壳不动 |
| `src/studio/` | Flutter，`lib/asset`（资产抽查）、`lib/data`（标注规则）、`lib/meta` | 三块都是 fiction/memory 那套建的，按桌面端重设 |
| `src/provider/` | Go，只剩 `/healthz`、`/version` 与 `/me`（账号回查身份云 qtcloud-auth），`provider/v0.1.0-alpha.2` | 共用计算（模型调用、数据读写、任务编排）一条接口都还没开 |
| `src/lite/` | Taro，小程序与 H5 各一版；纯静态，`src/data/ideas.ts`、`goals.ts` 手写；接 provider 那套已撤 | 对话入口一次都还没走过 |
| `src/site/` | React + Vite 官网，`data/works.ts`、`streams.ts`、`activities.ts` 三份创作数据 | 创作数据待删，只留公开信息 |

## 阶段一：先清空旧架构

清空旧代码是阶段二的前置：fiction/memory 那套接口不清完，共用计算就会从废弃的 chapters、memory 接口上长出来。**清的是代码，provider 端位保留。**

- [x] 删 `src/provider/` 的 fiction/memory 面：chapters、memory 两条 API，`QTFOUNDER_FICTION_PATH`、`QTFOUNDER_MEMORY_PATH` 两个环境变量契约，连同只为它服务的 `cmd/mint`（`provider/v0.1.0-alpha.2` 完成；自签 RS256 JWT 双层鉴权同步退役，账号改接身份云 qtcloud-auth）
- [ ] 删 `src/site/` 三份创作数据文件与消费它们的页面（`App.tsx`、`pages/WorkDetail.tsx`）
- [ ] `src/studio/` 三块旧模块处置：移 qtcloud 后清空（见「迁移」节），或先只留入口（照 2026-10-17 归档的先例）
- [ ] `docs/` 五篇清掉 fiction/memory 段，目录按新定位重排（user-guide 按端位分篇）

验收：`grep -ri 'fiction\|memory' src/ docs/` 只剩 CHANGELOG 里的历史条目；studio、provider、cli、site 各自的构建与测试命令仍过。

## 阶段二：provider 立起来做共用后台计算

- [ ] 定接口面：端位往 provider 要什么。先只分三类——模型调用、数据读写、任务编排——每类只开一条接口。三类没分完之前不写抽象层
- [ ] 重起 `src/provider/`：在 `/healthz`、`/version` 之外开第一条共用计算接口（`/me` 账号接口已通，鉴权接身份云 qtcloud-auth，不再自签 JWT）
- [ ] 任一端位接第一条真链路：lite 或 cli 先跑通，另一端口径照它
- [ ] 部署链路照旧（FC + 现有 workflow），不新开一套

待拍板：provider 的语言与形态——留 Go 重写，还是照 Hermes 的形态换一套。判据按三个成本写：四端都要接（cli 在本机跑也得取得到）、要能上 FC（`deploy-lite.yml` 那套链已通）、鉴权与配置现成。这条不定，阶段二第一条就写不了。

验收：cli 在本机敲一条命令，报告里的计算来自 provider（断网可验：关掉 provider，这条退非 0 并说清连不上）；lite 与 studio 走同一个接口拿到同样的结果。

## 阶段三：两个新端位立起来

### lite：对话接口

- [ ] 定入口形态：微信里说一句、飞书里说一句，还是 H5 小程序打底。Hermes 的先例是先接平台适配器，界面长在对话里
- [ ] 第一条链路：说一句话 → provider 算完回一句（记一条想法／查一条状态任选一条先做）
- [ ] 静态手写的 `ideas.ts`、`goals.ts` 退成 provider 里的数据，不在仓里手改

验收：手机上给 lite 发一句话，落进 provider 存下来，第二天再看还在。

### studio：桌面端

- [ ] 重设三职能（资产、创作、思考），照桌面端定位——驻留、多步、能看全进程
- [ ] 第一条能用的路径：不接 provider 的离线壳先跑起来，再往里接
- [ ] `lib/asset` 若迁 qtcloud，迁完再决定要不要重建

验收：桌面端连上 provider，不敲命令行也能完成 lite 能做的那件事。

### site：公开信息

- [ ] 只留展示：公开信息、作品、入口链接；删掉之后页面里不再有要登录、要写的功能
- [ ] 加回一条数据来源（provider 的公开读接口，或构建期静态取数），不手写两份

验收：官网内容更新不再改前端代码。

## 阶段四：四端一线

- [ ] 一次真实动作在四个端位各走一遍（例如记一条想法：cli 敲命令、lite 说一句、studio 点两下，site 上能看见公开的那部分）
- [ ] 一个端位出故障，另一个端位说得出原因，不静默

验收：四个端位指向同一个 provider，结果的形状一致。

## 迁移（能力往外迁，端位不迁）

把 studio 里的能力实现移到 qtcloud，本仓留端位。

### 资产

- [x] `asset` CLI（`contract`／`catalog`／`relation`／`axiom`）迁 qtcloud-asset 的 `schema` 子命令组，契约改内嵌默认兜底，qtfounder 侧整体下线（2026-12-17）
- [ ] 评估是否以及如何基于 OSS 的资产管理功能合并

### 写作

- [ ] 封装到 toolkit 仓库，然后对比写作云

## 不做

- 端位各存一份计算：想算的事一律上 provider
- 官网承载加工：site 只展示
- studio 重新长成一套 qtcloud 的缩小版：它是桌面端，不是第二个后台
- 为五个端位对称而对称：site 在 Hermes 没有对应物，不为对齐硬造一个

## 顺序理由与后置代价

先清空再重建：带病的数据源上长不出共用计算，删完才知道接口面该有几条。先 cli 或 lite 通一条再到另一端：一条真链路跑通了，接口面的形状是试出来的，不是设计出来的。

后置代价：清空阶段短期没有可用的 studio、provider；如果先动新端位再清旧架构，两边会互相牵制，最后分不清哪一版是对的。

## 待拍板

各阶段里的待拍板项落地之前，不动对应阶段的第一条：

- provider 的语言与形态（阶段二）
- studio 三块旧模块已清、端位只留入口（2026-12-21 定；`lib/asset`、`lib/data`、`lib/meta` 与其依赖、测试、契约资产一并删除）
- lite 的入口形状：微信、飞书，还是 H5 打底（阶段三）
