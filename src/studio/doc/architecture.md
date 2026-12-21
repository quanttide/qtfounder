# 架构

## 当前分层

```text
lib/main.dart                  入口：StudioApp（MaterialApp）+ StudioStatusPage（一页现状说明）
test/widget_test.dart          入口可渲染、说明文案存在
```

只有一层：入口与一个无状态页面，不碰文件系统、不连网络、不读配置。

## 依赖

运行时依赖只有 `flutter`（`flutter: uses-material-design: true`）；开发依赖 `flutter_test`、`flutter_lints`，lint 集为 `package:flutter_lints/flutter.yaml`。

原 `lib/data`、`lib/asset`、`lib/meta` 三块及其依赖（`flutter_bloc`、`equatable`、`path`、`yaml`、`toml`、`http`、`intl`）已随块删除，见 [CHANGELOG](../CHANGELOG.md)。

## 归档业务层

`data/archive/platform/qtfounder/studio/` 保存归档的 bloc / models / repositories / screens / services / config。它们是历史参考，不是当前运行代码；文档不把其中的类当作现有 API。

## 重设约束

- 定位是家庭记忆：记住家里东西放在哪、快递到没到，家人共用。界面从这三个问题出发，不从旧的资产 / 标注 / 契约结构出发。
- 重设时在 `lib/` 下按模块分层添加（models / repos / states / screens），先定数据层再接页面，不把归档代码整块搬回。
- 依赖按实际需要加回，不加未被引用的包；入口保持单页可启动，直到新界面成形。
