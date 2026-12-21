"""execute：待办的收与抽。存储隔离在临时数据目录里。"""

import json


def test_空池抽签退3并给提示(cli):
    code, payload = cli.error("execute", "draw", "--json")
    assert code == 3
    assert payload["error"]["code"] == "NOT_FOUND"
    assert "待办池是空的" in payload["error"]["message"]
    assert payload["error"]["hint"]


def test_收一件并报池里数量(cli):
    result = cli.ok("execute", "collect", "写端到端测试")
    assert "已收" in result.stdout
    assert "池里待抽 1 件" in result.stdout


def test_json回执列出收下的待办(cli):
    payload = cli.json("execute", "collect", "写文档", "--json")
    assert len(payload["collected"]) == 1
    todo = payload["collected"][0]
    assert todo["id"].startswith("tdo_")
    assert todo["text"] == "写文档"
    assert todo["priority"] == 1
    assert todo["at"]
    assert payload["deduplicated"] == 0
    assert payload["pending"] == 1


def test_同文本再次收下只报去重(cli):
    cli.json("execute", "collect", "写文档", "--json")
    payload = cli.json("execute", "collect", "写文档", "--json")
    assert payload["collected"] == []
    assert payload["deduplicated"] == 1
    assert payload["pending"] == 1


def test_优先级从1起(cli):
    code, payload = cli.error("execute", "collect", "零号", "--priority", "0")
    assert code == 2
    assert payload["error"]["code"] == "USAGE"


def test_空文本退2(cli):
    code, payload = cli.error("execute", "collect", "  ")
    assert code == 2
    assert "不能为空" in payload["error"]["message"]


def test_stdin批量收待办(cli):
    batch = json.dumps({"todos": [{"text": "甲", "priority": 2}, {"text": "乙"}]})
    payload = cli.json("execute", "collect", "--stdin", "--json", stdin=batch)
    assert [todo["priority"] for todo in payload["collected"]] == [2, 1]
    assert payload["pending"] == 2


def test_位置参数与stdin只能给一个(cli):
    code, payload = cli.error("execute", "collect", "甲", "--stdin")
    assert code == 2
    assert payload["error"]["code"] == "USAGE"


def test_stdin不是合法json退2(cli):
    code, payload = cli.error("execute", "collect", "--stdin", stdin="{oops")
    assert code == 2
    assert "stdin 不是合法 JSON" in payload["error"]["message"]


def test_抽走的一件进drawn留痕(cli):
    collected = cli.json("execute", "collect", "甲", "--json")
    todo_id = collected["collected"][0]["id"]

    drawn = cli.json("execute", "draw", "--json")
    assert drawn["id"] == todo_id
    assert drawn["pending"] == 0
    assert drawn["drawn_at"]

    pool = json.loads((cli.data_dir / "execute.json").read_text())
    assert pool["pending"] == []
    assert pool["drawn"][0]["id"] == todo_id
