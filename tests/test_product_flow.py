"""product：澄清记录、需求清单、重复差立规则、清理归档。

四步串成一条链：记一次差 → 看需求 → 重复差成候选 → 立规则 → 清掉记录。
"""

import json

TASK = "端到端测试"


def _clarify(cli, task=None, before="原以为按钮够宽", actual="按钮太窄", prompt="请按内容自适应宽度"):
    payload = {"before": before, "actual": actual, "prompt": prompt}
    if task is not None:
        payload["task"] = task
    return cli.json("product", "clarify", "--stdin", "--json", stdin=json.dumps(payload))


def test_记一条澄清并开一个新需求(cli):
    outcome = _clarify(cli, task=TASK)
    assert outcome["id"].startswith("clr_")
    assert outcome["requirement_id"].startswith("req_")
    assert outcome["deduplicated"] is False
    assert outcome["prompt"] == "请按内容自适应宽度"

    requirements = cli.json("product", "requirement", "--json")["requirements"]
    assert [item["id"] for item in requirements] == [outcome["requirement_id"]]
    assert requirements[0]["task"] == TASK
    assert requirements[0]["clarifications"] == 1


def test_同一条再交一次走去重(cli):
    first = _clarify(cli, task=TASK)
    again = _clarify(cli, task=TASK)
    assert again["deduplicated"] is True
    assert again["id"] == first["id"]
    assert again["requirement_id"] == first["requirement_id"]


def test_需求明细带澄清正文(cli):
    outcome = _clarify(cli, task=TASK, before="甲", actual="乙", prompt="丙")
    detail = cli.json("product", "requirement", "--id", outcome["requirement_id"], "--json")
    assert detail["task"] == TASK
    assert detail["clarifications"][0]["before"] == "甲"
    assert detail["clarifications"][0]["actual"] == "乙"
    assert detail["clarifications"][0]["prompt"] == "丙"


def test_需求不存在退3并带hint(cli):
    code, payload = cli.error("product", "requirement", "--id", "req_NOPE", "--json")
    assert code == 3
    assert payload["error"]["code"] == "NOT_FOUND"
    assert payload["error"]["hint"]


def test_同一需求里重复的实际才成候选(cli):
    first = _clarify(cli, task=TASK, before="a", actual="按钮太窄", prompt="p1")
    # 不给 --task 就挂到最近一次需求上；before 不同，所以不是重复提交
    second = _clarify(cli, before="b", actual="按钮太窄！", prompt="p2")
    assert second["requirement_id"] == first["requirement_id"]

    requirements = cli.json("product", "requirement", "--json")["requirements"]
    candidate = requirements[0]["candidates"][0]
    assert candidate["actual_key"] == "按钮太窄"
    assert candidate["count"] == 2
    assert candidate["clarification_ids"] == [first["id"], second["id"]]


def test_立规则标出已处理的重复差(cli):
    first = _clarify(cli, task=TASK, before="a", actual="按钮太窄", prompt="p1")
    second = _clarify(cli, before="b", actual="按钮太窄！", prompt="p2")

    outcome = cli.json("product", "clarify", "--rule", "主按钮按内容自适应", "--json")
    assert outcome["source"] == [first["id"], second["id"]]
    assert (cli.data_dir / "rules.md").read_text().splitlines() == ["- 主按钮按内容自适应"]

    # 第二次立规则时，那两条已处理过，不再算新的重复差
    again = cli.json("product", "clarify", "--rule", "第二条规则", "--json")
    assert again["source"] == []


def test_organize按归一化键聚类并带出规则(cli):
    _clarify(cli, task=TASK, before="a", actual="按钮太窄", prompt="p1")
    _clarify(cli, task=TASK, before="b", actual="按钮太窄！", prompt="p2")
    cli.json("product", "clarify", "--rule", "主按钮按内容自适应", "--json")

    organized = cli.json("product", "organize", "--json")
    assert organized["clusters"][0]["key"] == "按钮太窄"
    assert organized["clusters"][0]["count"] == 2
    assert organized["rules"] == ["主按钮按内容自适应"]


def test_清理只删点名的记录(cli):
    _clarify(cli, task=TASK, before="a", actual="甲", prompt="p1")
    second = _clarify(cli, before="b", actual="乙", prompt="p2")

    cleared = cli.json("product", "clear", "--id", second["id"], "--json")
    assert cleared["removed"] == [second["id"]]
    assert cleared["missing"] == []
    assert cleared["left"] == 1

    missing = cli.json("product", "clear", "--id", "clr_NOPE", "--json")
    assert missing["removed"] == []
    assert missing["missing"] == ["clr_NOPE"]
    assert missing["left"] == 1


def test_规则与任务不能同时给(cli):
    code, payload = cli.error("product", "clarify", "--rule", "x", "--task", "y")
    assert code == 2
    assert payload["error"]["code"] == "USAGE"


def test_规则文本不能为空(cli):
    code, payload = cli.error("product", "clarify", "--rule", "   ")
    assert code == 2
    assert "需要一段文本" in payload["error"]["message"]
