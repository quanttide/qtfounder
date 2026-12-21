# 路线图

## 当前状态

- [x] 入口 `lib/main.dart`：一页说明「家庭记忆的桌面端尚未重设」，`flutter analyze` / `flutter test` 全绿
- [x] 旧三块已清：`lib/asset`、`lib/data`、`lib/meta` 与它们的路由、测试、专用依赖、`assets/contracts/` 契约一并删除（2026-12-21，见 [CHANGELOG](CHANGELOG.md)）

## 下一步

- [ ] 端位按家庭记忆重设：先定「东西放在哪 / 快递到没到 / 家人共用」三件事的数据形态与存储位置
- [ ] 数据层重建：按新形态恢复 repository，不沿用 fiction / memory 契约（fiction / memory 已废弃，2026-11-04）
- [ ] 首屏：一家人看得懂的入口，别按工程概念分栏

## 已知偏差

- 归档业务代码 `data/archive/platform/qtfounder/studio/` 仍留在父仓，仅作历史参考，不作为重建依据
