# 量潮创始人官网（qtfounder site）

`founder.quanttide.com` 的静态站。**只展示公开信息：一句话定位、一张结构图、一个入口**，不承载创作内容、不做登录与写入。

一句话定位（口径同仓根 [README.md](../../README.md) 与 [ROADMAP.md](../../ROADMAP.md)）：家庭记忆——记住家里东西放在哪、快递到没到，家人共用。入口是 `lite`（`https://lite.founder.quanttide.com/`），数据与提醒在 `provider`。

> 创作数据已删（2026-12-21）：`data/works.ts`、`data/streams.ts`、`data/activities.ts` 三份创作数据与消费它们的页面（`/fictions`、`/articles`、`/games`、`/tools`、作品详情、创作域矩阵）连同 `data/works/` 下的正文一并移除，站点收敛为下面这一页。

## 技术栈

- React 19 + TypeScript
- Vite 6
- 单页，无路由（`react-router-dom` 已随之移除）

## 开发

```bash
npm install
npm run dev
```

## 构建与校验

```bash
npm run build   # tsc -b && vite build
npm run lint    # eslint
npm run preview
```
