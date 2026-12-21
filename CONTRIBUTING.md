# CONTRIBUTING

面向 qtfounder 的**贡献者**：参与开发的规则与约定。开发环境搭建与命令见 [docs/dev-guide/index.md](docs/dev-guide/index.md)。

## 文档定位

| 文档 | 回答的问题 |
|------|-----------|
| [docs/dev-guide/index.md](docs/dev-guide/index.md) | 如何开发（结构/环境/命令） |
| 本文件 | 如何合规地贡献（规则/约定） |

## 迁移期：去处在 qtcloud-*

本仓整体目标是把内容逐渐提交到各个 `qtcloud-*` 独立仓。先例：`meta` → `qtcloud-meta`（`cli/v0.1.0` 已迁出）；`infra` → `qtcloud-infra`（已定未迁）。

- 新功能先问归哪个领域、落哪个 `qtcloud-*`，不默认进本仓
- 未迁模块以维护修错为主，不扩大功能面
- 迁移去处与批次逐个拍板；动手时先定口径、只移动不改写，分层提交照旧
- fiction/memory 架构已废弃：涉及它的改动只做删除，不扩建；**provider 端位保留**，旧代码清完后接新需求，别把「清理旧代码」误读成「拆掉这个端位」

## 提交约定

遵循 Conventional Commits：

| 类型 | 说明 | 示例 |
|------|------|------|
| `feat` | 新功能 | `feat: 章节详情页` |
| `fix` | 修复 | `fix: 章节排序字典序错误` |
| `docs` | 文档 | `docs: 更新 user-guide` |
| `refactor` | 重构 | `refactor: 数据加载解耦` |
| `test` | 测试 | `test: 章节加载用例` |
| `chore` | 构建/工具 | `chore: 更新依赖` |

## 提交前验证（门禁）

| 模块 | 必跑命令 |
|------|---------|
| studio | `flutter analyze && flutter test` |
| provider | `go build ./... && go vet ./... && go test ./...` |
| cli | `cargo build && cargo test` |
| site | `npm run build` |
| 端到端（仓根） | `python3 -m pytest` |

本地双绿（格式 + lint 通过）约等于 CI 绿；CI 失败先查是格式差异还是逻辑错误。

## API 兼容约定（自 `cli/v0.1.0` 起）

CLI 的 API 有五张脸：命令面（子命令与参数）、输出面（`--json` 结构，以及 Skill 正文里引导 AI 读的文本）、退出码、落盘格式（`execute.json`、product 数据、`.skill-lock.json`、git 钩子）、契约文件格式（各检查器的 `default-contract.toml`）。`cli/v0.1.0` 起冻结：破坏性变更 bump minor，其余照常 patch。

退出码自 `cli/v0.1.0` 起四码，正本是 CLI 仓 `src/cli/src/core/exit.rs` 的常量与注释，各命令只消费：

| 码 | 常量 | 语义 |
|----|------|------|
| 0 | `OK` | 跑通无命中 |
| 1 | `FINDINGS` | 跑通有命中（审计有发现、判类为拒） |
| 2 | `USAGE` | 用法或环境错（参数不认识、契约读不了） |
| 3 | `NOT_FOUND` | 目标缺席：输入写法没错、对象不在 |

2 与 3 的分界一句话：输入写法没错、对象缺席 = 3。

| 类别 | 情形 | 版本 |
|------|------|------|
| 破坏 | 删改子命令或参数名；JSON 删字段或改名；退出码语义变化；契约 schema 改语义；落盘格式不兼容 | minor |
| 兼容 | 新增子命令、参数或 JSON 字段；规则库加检查项；修误报 | patch |
| 配套 | 默认阈值调整（阈值属配置不属 API） | patch |

- 废弃不删：要改名的先留旧名并打废弃警告，跨一个 minor 再删
- JSON 只增不删：字段只加不减，删改即破坏
- Skill 正文写死命令用法，属兼容承诺的一部分：动命令面后跑 `qtfounder agent skill install check`，确认漂移报得出来

## 分层提交

1. 模块内（src/studio 等）提交推送
2. 父仓库（quanttide-founder）`chore: update qtfounder submodule` 更新指针并推送
3. 禁止在子仓库做父仓库的事，反之亦然

## 文档同步要求

重要变更（新功能/结构变化/方向调整）后，同步更新：

- `STATUS.md`（模块版本/状态）
- `CHANGELOG.md`（版本记录）
- 对应模块 `ROADMAP.md`（任务勾选/新增）

## 数据源一致

环境变量命名（`QTFOUNDER_*`）跨模块统一，不另起名。配置方法见 dev-guide。

## 目录即语义

- 有实体才建目录；不擅自移除空目录和占位文件
- 修改前确认"改内容 vs 改名字"、"替换 vs 并存"
