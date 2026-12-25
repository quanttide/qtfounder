# Studio 路线图

家庭记忆的 Flutter 桌面端：驻留、多步、能看全进程。数据与计算一律来自 provider，本端只管展示与操作，不各存一份计算。

## 当前状态（2026-12-25，`studio/v0.0.3`）

- [x] 入口 `lib/main.dart` 只留一页现状说明（「家庭记忆的桌面端尚未重设」），`flutter analyze` / `flutter test` 全绿
- [x] 旧三块已清：`lib/asset`、`lib/data`、`lib/meta` 与它们的路由、测试、专用依赖、`assets/contracts/` 契约一并删除（2026-12-21）

## 阶段一：接上 provider（家庭记忆）

- [ ] 定账号与配置：provider 基址怎么注入（`--dart-define` 还是运行时配置）、桌面端登录 / 令牌怎么拿（身份云 qtcloud-auth），与 lite 同一口径
- [ ] 数据层：Family / Event 模型与 repository，字段对齐 provider `/family`（不复用归档代码，不沿用 fiction / memory 契约）；错误按 provider 统一错误体展示
- [ ] 首屏：一家人看得懂的入口，回答「东西放在哪 / 快递到没到 / 家人共用」，不按工程概念分栏
- [ ] 验证：`flutter analyze && flutter test && flutter build web`；连 provider 能读 `/family/families` 并写一条事件

## 阶段二：天气与穿衣提醒

- [ ] 天气卡片：展示 provider 当日天气与穿衣建议（同一 `GET /weather/today`），不在 studio 调上游天气 API、不在本地算规则
- [ ] 文案与模型口径：第一版不接大模型；天气与穿衣建议由 provider 规则计算并以模板文案返回，studio 只渲染结构化的 `weather` / `advice` 字段，不生成文案
- [ ] 提醒配置与展示：`remindDeadline` / `remindLocation` 开关（Family 字段已有），穿衣提醒开关待 provider 定；桌面端只展示与开关，发送由 provider / 通道决定
- [ ] 桌面端是否承接本机通知，还是只做页面展示，待提醒通道拍板

## 不做

- 不本地存一份家庭 / 天气数据，不算穿衣规则
- 不在 studio 接大模型或生成穿衣文案（统一由 provider 规则 + 模板给）
- 不搬回归档代码，不按旧资产 / 标注 / 契约结构重建
- 不先把旧功能复刻出来，先把家庭记忆的真实链路跑通

## 待拍板

- 桌面端账号 / 令牌形态（身份云登录）
- provider 基址的配置注入方式
- 天气归属与提醒通道（与 provider 路线图同一拍板）

## 验收

- 桌面端连上 provider，不敲命令行也能完成 lite 能做的那件事（见仓根 ROADMAP）
- 天气卡片与 lite 同接口同结果
- 不依赖本地手写数据即可展示家庭档案与事件

## 已知偏差

- 归档业务代码 `data/archive/platform/qtfounder/studio/` 仍留在父仓，仅作历史参考，不作为重建依据
