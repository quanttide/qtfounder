# 量潮创始人工作台 · Studio

`qtfounder_studio` 是 qtfounder 的 Flutter 桌面端（studio 端位）。qtfounder 的定位已收敛为**家庭记忆**：记住家里东西放在哪、快递到没到，家人共用。

## 当前状态

端位待按家庭记忆重设。`lib/` 下只剩入口 `lib/main.dart`，启动后是一页说明「家庭记忆的桌面端尚未重设」，没有任何业务界面。

原 `lib/asset`（资产抽查）、`lib/data`（标注规则设计）、`lib/meta`（契约元数据）三块是按 fiction / memory 旧架构建的，已整体清空——连同它们的模型、页面、命名路由、测试、只服务它们的依赖（`flutter_bloc`、`equatable`、`path`、`yaml`、`toml`、`http`、`intl`、`cupertino_icons`）与 `assets/contracts/` 里的 fiction / memory 契约。原因见 [CHANGELOG](CHANGELOG.md)。

## 目录

```text
src/studio/
├── lib/main.dart      入口：一页端位现状
├── test/widget_test.dart
├── doc/
├── CHANGELOG.md
├── ROADMAP.md
└── pubspec.yaml       依赖只剩 flutter
```

## 开发

```bash
cd apps/qtfounder/src/studio
flutter pub get
flutter analyze
flutter test
flutter run -d linux
```

## 文档

- [Studio 文档](doc/index.md)
- [架构](doc/architecture.md)
- [路线图](ROADMAP.md)
- [CHANGELOG](CHANGELOG.md)
