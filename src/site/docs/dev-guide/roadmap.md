# ROADMAP

量潮创始人官网（qtfounder site）。定位于「只展示公开信息」，创作数据已清空（2026-12-21）。

## 现状

- 一页：一句话（家庭记忆）、一张结构图（家人 → lite → provider）、一个入口（lite）。
- 无路由、无导航、无登录与写入；`react-router-dom` 已移除。
- `npm run build` 与 `npm run lint` 通过。

## 待做

| 任务 | 说明 |
|------|------|
| 内容接 provider 公开读接口 | 官网内容更新不再改前端代码（仓根 ROADMAP「阶段三 · site：公开信息」） |
| 端位 ROADMAP 立起来 | 本文件按端位惯例收敛成正式版 |

## 不做

- 承载创作内容、作品列表、作品详情。
- 加登录、加写入、加表单。
- 手写第二份数据（与 provider 重复）。

## 验收

- `npm run build` exit 0；`npm run lint` 无报错。
- 页面只出现公开信息；没有指向已删路由的链接。
