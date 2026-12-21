# 端到端测试

黑盒地跑构建出来的二进制：CLI（`src/cli`，cargo）与 provider（`src/provider`，go）。
测试用 Python 写，工程配置在仓根 `pyproject.toml`。

## 跑

```bash
python3 -m pytest                                   # 全量
python3 -m pytest tests/test_execute_flow.py -q     # 单个文件
```

夹具第一次会跑 `cargo build`（debug）与 `go build`（provider），之后由工具链自己增量。
缺 `cargo`、`go` 或 `git` 时，对应用例跳过，不假装通过。

CI 在 `.github/workflows/verify.yml` 的 `e2e` job 里跑同一套：装好 Rust、Go、Python 三个工具链后 `python3 -m pytest -q`。

## 隔离

每条用例一份临时 `QTFOUNDER_DATA`、`XDG_DATA_HOME` 与 `HOME`；provider 起在随机端口，缺省纯内存；git 用例只改临时仓的 `core.hooksPath`。跑完不动开发者的本机状态。

## 覆盖

| 文件 | 被测面 |
|---|---|
| `test_cli_smoke.py` | 入口、`--version`、`--help`、未知子命令退 2 |
| `test_product_flow.py` | 澄清 → 需求 → 候选 → 立规则 → 清理 |
| `test_execute_flow.py` | 收待办、去重、抽签、空池退 3 |
| `test_data_flow.py` | 规则、任务包、结果导入与统计 |
| `test_infra_flow.py` | 订阅登记、`emit`、`run`、`fire` |
| `test_design_review.py` | 字号与主按钮走查的退出码 |
| `test_git_hook.py` | 钩子装、查、卸 |
| `test_agent_skill.py` | Skill 写法检查与命令覆盖 |
| `test_provider_api.py` | `/healthz`、`/version`、家庭记忆 REST、快照重启 |

`/me` 要回查身份云，离线端到端不覆盖。
