# 架构

## 当前分层

```text
lib/main.dart                               入口：StudioApp + 无令牌提示
lib/config.dart                             运行期配置：provider 基址与令牌（dart-define）
lib/models/family.dart                      Family / FamilyEvent（对齐 provider 字段）
lib/models/weather.dart                     WeatherDaily / WeatherAdvice / WeatherSnapshot（对齐 /weather/today）
lib/repos/family_repository.dart            FamilySource 抽象与 FamilyRepository（http + 统一错误体；fetchFamilies / fetchEvents / addEvent / updateFamily / fetchWeatherToday）
lib/screens/home_screen.dart                首屏家庭记忆：家人 / 提醒开关 / 东西放在哪 / 快递与动态 / 今天穿什么；写事件、切家庭、刷新
test/family_test.dart                       模型解析与仓库 MockClient 用例（含 addEvent / updateFamily / fetchWeatherToday）
test/widget_test.dart                       无令牌、首屏、写事件、提醒开关、天气卡片、错误态
```

数据只从 provider 读取，本端不存也不计算规则；当前用 `FutureBuilder` 管理异步状态，没有独立的 states 模块。

## 依赖

运行时依赖：`flutter`（`uses-material-design: true`）与 `http ^1.6.0`（访问 provider）；开发依赖 `flutter_test`、`flutter_lints`，lint 集为 `package:flutter_lints/flutter.yaml`。

原 `lib/data`、`lib/asset`、`lib/meta` 三块及其依赖（`flutter_bloc`、`equatable`、`path`、`yaml`、`toml`、`intl`）已随块删除；`http` 在 `alpha.1` 按需加回，其余待用到再加，见 [CHANGELOG](../CHANGELOG.md)。

## 归档业务层

`data/archive/platform/qtfounder/studio/` 保存归档的 bloc / models / repositories / screens / services / config。它们是历史参考，不是当前运行代码；文档不把其中的类当作现有 API。

## 重设约束

- 定位是家庭记忆：记住家里东西放在哪、快递到没到，家人共用。界面从这三个问题出发，不从旧的资产 / 标注 / 契约结构出发。
- 在 `lib/` 下按模块分层（models / repos / screens，需要时再加 states），先定数据层再接页面，不把归档代码整块搬回。
- 依赖按实际需要加回，不加未被引用的包。
