# qtfounder CLI 命令迁移方案

按 `meta`、`write`、`code`、`language`、`docs`、`think` 六轮先例，将 `apps/qtfounder/src/cli/` 剩余命令组逐个迁入对应 `qtcloud-*` 独立仓，`qtfounder` 只留端位壳。

## 一、剩余命令盘点与去向

当前 `apps/qtfounder/src/cli/src/` 剩 9 个命令组：

| 命令组 | 目标仓 | 目标仓 `src/cli` 现状 | 仓内耦合 | 随发 Skill | 迁移状态 |
|---|---|---|---|---|---|
| `asset` | `quanttide-asset/apps/qtcloud-asset` | 已有 `src/cli`（`run`/`scan`/`validate`/`maintain`/`config`/`oss`/`version`） | 仅 `core::contract::find` | 无 | **下一个抽取** |
| `design` | `quanttide-design/apps/qtcloud-design` | 刚初始化 `src/cli`（`review` 四层网页语用，工作区有未提交改动） | `crate::agent::registry`（`principles` 读 `design-review`） | `design-review` | 待目标仓落盘并定 `review` 命名 |
| `product` | `quanttide-product/apps/qtcloud-product` | 已有 `src/cli`（`requirement`/`story`/`roadmap`/`release`/`doctor`） | `core::exit`；被 `execute`、`data` 反向依赖 | `product-collect`、`product-organize` | 待先解耦 `AppError`/`store` 并定 `requirement` 边界 |
| `execute` | `quanttide-execute/apps/qtcloud-execute` | 已有 `src/cli`（纯 HTTP 客户端：`lists`/`tasks`/`add`/`update`/`delete`） | `crate::product::{AppError, store}` | `execute-collect` | 待先解耦 `product` 并定本地池与纯客户端边界 |
| `data` | `quanttide-data/apps/qtcloud-data` | 已有 `src/cli` v0.3.3（DataOps 规格/管道 CLI） | `crate::product::{AppError, store}` | 无 | 待先解耦 `product` 并定标注三样与 DataOps 边界 |
| `agent` | `quanttide-agent/apps/qtcloud-agent` | 已有 `src/cli`（`registry status`、`session list/show/audit`） | `core::contract::find`、`quanttide_founder::agent::skill`、`build.rs` 嵌本仓 `skills/` | 无（本身是 Skill 安装/lint/relation 宿主） | 暂缓：强绑定 `qtfounder` 自身 Skill 发布与 `qtfounder <scope>` 校验 |
| `git` | `quanttide-devops/apps/qtcloud-devops` | 已有 `src/cli` v0.12.0-alpha.4（含 `source/git/submodule.rs`） | `narrative_engineering`（`hook run pre-commit`） | 无 | 暂缓：主仓 `.githooks/` 直接调 `qtfounder git hook run pre-commit`，且需与 `qtcloud-devops` 子模块检查去重 |
| `infra` | `quanttide-infra/apps/qtcloud-infra` | 无 `src/cli`（仅 `assets/skills/`） | `core::exit`、`core::store` | 无 | 暂缓：`ROADMAP.md` 与 `infra.md` 前置（任务一、二）未过，且 `.githooks/pre-commit` 调 `qtfounder infra fire pre-commit` |
| `audit` | `quanttide-audit/apps/qtcloud-audit` | 无 `src/cli`（仅 `python_sdk`） | `narrative_engineering` + `qtcloud_docs_cli` | 无 | 暂缓：`data/roadmap/qtfounder/index.md` 已定在冻结收口时一并定 |

## 二、抽取顺序

1. **第一批（立即动手）：`asset` → `qtcloud-asset`**
   - 零仓内反向依赖、无同名子命令冲突、无随发 Skill、无钩子硬绑定。
   - 顺带收口 `data/roadmap/qtfounder/index.md` 记的契约双源问题（`asset` 改内嵌默认兜底后，`qtfounder` 侧仅余 `agent` 一层）。
   - 口径说明：按 `code`/`language`/`docs`/`think` 五轮先例直接迁入 `qtcloud-asset` 的 `src/cli`，不先绕 `packages/quanttide-founder-toolkit`；toolkit 收敛留到冻结收口统一处理。
2. **第二批（先解耦再迁）：`design` → `product` → `execute` / `data`**
   - `design`：等 `qtcloud-design` 当前未提交改动落盘，拍板 `qtfounder design review`（字号/主按钮）与 `qtcloud-design review`（四层网页语用）的合并或拆名，并解除 `principles` 对 `crate::agent::registry` 的依赖。
   - `product`：先把 `execute`、`data` 对 `crate::product::{AppError, store}` 的依赖下沉到 `core`（或各自独立），再拍板澄清记录库与 `qtcloud-product requirement`（用户故事文档）的边界。
   - `execute`、`data`：解除 `product` 依赖后，分别拍板本地待办池与标注三样在目标 CLI 中的定位。
3. **第三批（壳层与前置未过，暂不迁）：`agent`、`git`、`infra`、`audit`**
   - 待 `qtfounder` 侧随发 Skill 全部迁完、`.githooks` 入口解耦、`infra` 任务一/二验收通过、冻结收口拍板 `audit` 后再动。

## 三、迁移惯例（五轮先例收口）

每迁一个命令组，按四步走完：

1. **目标仓迁入**（`quanttide-<域>/apps/qtcloud-<域>/src/cli/`）
   - 原样迁入模块源码、契约（`default-contract.toml`）与单测，只移动不改写。
   - 契约查找改内嵌默认兜底（`include_str!`），查找顺序：`--rules` → `QTCLOUD_<域>_<模块>_CONTRACT` → 从当前目录逐级向上 → `~/.config/qtcloud-<域>/<模块>/` → 内嵌默认。
   - 注册到目标 CLI 的 `Cargo.toml`、`src/lib.rs`、`src/main.rs`，同步目标仓 `README.md`、`CHANGELOG.md` 与模块文档。
   - 验证：`cargo fmt --check`、`cargo clippy --all-targets -- -D warnings`、`cargo test` 全绿。
2. **`qtfounder` 侧下线**（`apps/qtfounder/src/cli/`）
   - 删 `src/<模块>/` 全量与 `src/main.rs` 接线，摘除不再使用的依赖。
   - `src/agent/default-contract.toml` 的 `cli_scopes` 摘除该命令组；同步 `src/agent/relation.rs`、`src/agent/tests.rs`、`tests/agent_skill.rs` 中以该命令组为夹具的断言。
   - 删 `docs/user-guide/<模块>.md`、`docs/api-reference/<模块>.md` 与 `docs/myst.yml` 目录项，同步 `docs/index.md`、`docs/dev-guide/`、`README.md`、`CHANGELOG.md`。
   - 留仓 Skill 若引用旧命令则改指新命令；随迁 Skill 则同步更新 `src/agent/registry.rs` 与 `tests/agent_skill.rs` 条数断言。
   - 验证：`cargo fmt --check`、`cargo clippy --all-targets -- -D warnings`、`cargo test` 全绿。
3. **路线图回写**（`data/roadmap/qtfounder/index.md`）
   - 迁移节记完成；契约双源、Skill lint 等条目同步收窄。
4. **分层提交推送**
   - `qtcloud-<域>` → `quanttide-<域>`（更新子模块指针）→ `apps/qtfounder` → `data/roadmap` → `quanttide-founder`（更新子模块指针）。

## 四、下一步执行：`asset` 迁入 `qtcloud-asset`

### 1. `qtcloud-asset` 侧

- 将 `apps/qtfounder/src/cli/src/asset/{mod.rs, contract.rs, catalog.rs, relation.rs, axiom.rs, default-contract.toml}` 迁入 `quanttide-asset/apps/qtcloud-asset/src/cli/src/schema/`（避开与现有 `contract.rs` 的命名冲突）。
- `schema/contract.rs` 改为内嵌默认兜底（`include_str!("default-contract.toml")`），环境变量改 `QTCLOUD_ASSET_CONTRACT`，用户级目录改 `~/.config/qtcloud-asset/asset/default-contract.toml`，去掉对 `qtfounder::core::contract::find` 的依赖。
- `src/cli/src/main.rs` 注册 `contract`、`catalog`、`relation`、`axiom` 四个子命令（支持全局 `--rules`），同步 `src/cli/README.md`、`src/cli/CHANGELOG.md`。
- 验收：`cargo fmt --check`、`cargo clippy --all-targets -- -D warnings`、`cargo test` 全绿；在非源码树临时目录跑 `qtcloud-asset contract` 直接可用（内嵌兜底生效）。

### 2. `qtfounder` 侧

- 删 `apps/qtfounder/src/cli/src/asset/` 全量与 `src/main.rs` 中 `mod asset` / `CliCommand::Asset` 分支。
- `src/agent/default-contract.toml` 的 `cli_scopes` 摘除 `"asset"`；更新 `src/agent/relation.rs`、`src/agent/tests.rs`、`tests/agent_skill.rs` 中以 `asset` 为夹具的断言（换用仍在 `cli_scopes` 的 `product` 或 `execute`）。
- 删 `docs/user-guide/asset.md`，更新 `docs/myst.yml`、`docs/index.md`、`docs/dev-guide/architecture.md`、`README.md`、`CHANGELOG.md`（子命令 9→8）。
- 验收：`cargo fmt --check`、`cargo clippy --all-targets -- -D warnings`、`cargo test` 全绿。

### 3. 路线图与提交

- `data/roadmap/qtfounder/index.md`：迁移节「资产」记完成；契约双源条目收窄到仅余 `agent` 一层。
- 按层提交推送：`qtcloud-asset` → `quanttide-asset` → `apps/qtfounder` → `data/roadmap` → `quanttide-founder`。
