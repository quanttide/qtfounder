# 开发指南

通用部分在根下，模块特定的进各自文件夹。

## 通用

- [架构](architecture.md)：五段流水，为什么 `code` 要 IR 而 `language` 不要。
- [加一条验收标准](adding-a-check.md)：一条检查住在四处，另加三种不该加的验收标准。
- [测试](testing.md)：真样本、反样本、契约可变，以及并行测试的临时文件坑。
- [本地与云端](local-and-cloud.md)：本地程序跟着平台模型适配，不写兼容层；为什么 `infra` 不校验事件名、不解析周期串、无人听的事件不报错。

路线图已迁至路线图仓 `data/roadmap/qtfounder/index.md`（CLI 方向）与 `qtfounder/docs.md`（文档审计阶段）；实现任务清单另见 [`src/cli/ROADMAP.md`](../../ROADMAP.md)。

## 文档审计

- [文档审计](docs/index.md)：为什么是 linter 而不是统计器，已有的表格层缺什么。

## `code` 模块

- [加一门语言](code/adding-a-language.md)：只写一份配置，`判断层`一行不改。

## `language` 模块

- [语义层怎么开发](language/sense-layer.md)：提示词在磁盘上、`temperature=0` 的理由、为什么不用外部 SDK。

## `journal` 模块

- [列出与归档（设计稿）](journal.md)：`list`/`archive` 已定，三处碎片解析与归档纪律；其余动词逐个分析中，未定案。

判断一份文档放哪：只对某一个子命令成立的，进该模块文件夹；两个子命令都适用的，留根下。拿不准就看例子里出现的是哪种介质。
