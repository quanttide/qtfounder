# Studio 文档

## 定位

qtfounder 是家庭记忆应用：记住家里东西放在哪、快递到没到，家人共用。studio 是它的 Flutter 桌面端端位。

**当前状态（`studio/v0.1.0-alpha.1`）：已接上 provider 的家庭与事件数据层。** 原 `lib/asset`（资产抽查）、`lib/data`（标注规则设计）、`lib/meta`（契约元数据）三块已整体清空，见 [CHANGELOG](../CHANGELOG.md)。

## 当前形态

- 无令牌时：`lib/main.dart` 提示用 `--dart-define=QTFOUNDER_API_TOKEN=<个人访问令牌>` 提供令牌，`--dart-define=QTFOUNDER_API_BASE_URL=...` 覆盖 provider 地址（默认线上 FC 触发器）
- 带令牌时：`lib/screens/family_list_screen.dart` 读 `GET /family/families` 列出家庭（加载/空/错误/刷新），显示成员与提醒开关
- 数据层：`lib/models/family.dart`（Family / FamilyEvent）；`lib/repos/family_repository.dart`（`FamilyRepository` 提供 `fetchFamilies` / `fetchEvents`，错误按 provider 统一错误体转 `ProviderException`）
- 没有：写事件、天气卡片、导航栏、命名路由、本机登录

## 文档

- [架构](architecture.md)：当前分层与重设约束
- [路线图](../ROADMAP.md)：当前状态与下一步

## 维护规则

文档跟着代码走：新增能力时更新对应文档，能力未实现时标为规划，不把已删除或归档代码的设计写成当前实现。子模块文档不链接父仓文件，跨仓库历史只写路径文本。
