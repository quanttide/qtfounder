# 量潮创始人工作台 · Studio

`qtfounder_studio` 是 qtfounder 的 Flutter 端位（studio）。qtfounder 的定位已收敛为**家庭记忆**：记住家里东西放在哪、快递到没到，家人共用。

线上：<https://studio.founder.quanttide.com/>（Flutter Web，令牌在页面上粘贴、只存本机浏览器）。

## 当前状态

已接上 provider（`0.1.0-alpha.4`）：首屏家庭记忆、天气卡片与提醒开关、页面粘贴令牌与线上站点可用。原 `lib/asset`、`lib/data`、`lib/meta` 三块是按 fiction / memory 旧架构建的，已整体清空，见 [CHANGELOG](CHANGELOG.md)。

## 目录

```text
src/studio/
├── lib/main.dart             入口：StudioApp + TokenPage（粘贴个人访问令牌）
├── lib/config.dart           运行期配置：provider 基址与令牌
├── lib/token_store.dart      令牌本机持久化（shared_preferences / localStorage）
├── lib/models/               Family / FamilyEvent、天气
├── lib/repos/                FamilyRepository（http 调 provider）
├── lib/screens/              HomeScreen：家人 / 提醒 / 收纳 / 动态 / 今天穿什么
├── web/                      入口页与 manifest
├── test/                     模型、仓库与 widget 用例
├── doc/
├── CHANGELOG.md
├── ROADMAP.md
└── pubspec.yaml
```

## 开发

```bash
cd apps/qtfounder/src/studio
flutter pub get
flutter analyze
flutter test
flutter run -d chrome          # 本地：页面粘贴个人访问令牌
```

`--dart-define=QTFOUNDER_API_BASE_URL=...` 覆盖 provider 地址，`--dart-define=QTFOUNDER_API_TOKEN=...` 可作默认令牌（否则在页面上粘贴）。

## 发布

推 `studio/*` tag（如 `studio/v0.1.0-alpha.4`）触发 `.github/workflows/deploy-studio.yml`：构建 Flutter Web → OSS 桶 `qtfounder-studio`（全量 no-cache）→ 刷新 CDN `studio.founder.quanttide.com`。

## 文档

- [Studio 文档](doc/index.md)
- [架构](doc/architecture.md)
- [路线图](ROADMAP.md)
- [CHANGELOG](CHANGELOG.md)
