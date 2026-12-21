# 量潮创始人文档

qtfounder 仓的文档站：CLI 的使用与开发约定，以及 provider 的 HTTP 接口。

## 这里有什么

| 目录 | 内容 |
|---|---|
| [用户指南](user-guide/index.md) | 使用者视角：能做什么、怎么用 |
| [开发指南](dev-guide/index.md) | 开发者视角：模块结构、环境与验证命令；另收 CLI 命令迁移方案 |
| [API 参考](api-reference/index.md) | provider 的 HTTP 接口与错误口径 |

## 本地构建

文档用 MyST 构建，导航以 [myst.yml](myst.yml) 的 `toc` 为准。

```bash
cd docs
myst start          # 本地预览
myst build --html   # 产物在 docs/_build/html/
```

## 发布

推 `main` 且改动 `docs/**` 时，`.github/workflows/deploy-docs.yml` 会构建并把产物同步到 OSS 桶 `qtfounder-site` 的 `/qtfounder/` 前缀。

- 地址：<https://docs.founder.quanttide.com/qtfounder/>
- 缓存：HTML 与入口不缓存，其余 5 分钟
- 首屏产物是 `index.html`，由本文件的 toc 第一项（`README.md`）生成；产物校验不过，部署直接停在构建之后，不会带着坏站上线

## 写新页

1. 按上面三类归位：`user-guide/`、`dev-guide/`、`api-reference/`
2. 把文件加进 [myst.yml](myst.yml) 的 `toc`，不加就不进导航
3. 本地 `myst start` 看一眼再提交
