"""data：标注规则、任务包与结果三份 JSON 的存取与统计。"""

import json

RULE_INPUT = {
    "name": "日记标注",
    "source": {"kind": "journal", "split": "blank-line"},
    "labels": [{"name": "fact", "label": "事实"}, {"name": "feeling", "label": "感受"}],
    "batch": 20,
}


def _save_rule(cli, **overrides):
    payload = dict(RULE_INPUT, **overrides)
    return cli.json("data", "rule", "save", "--stdin", "--json", stdin=json.dumps(payload))


def test_保存规则并生成id(cli):
    saved = _save_rule(cli)
    assert saved["id"].startswith("rul_")
    assert saved["labels"] == 2
    assert saved["path"] == str(cli.data_dir / "data" / "rules" / f"{saved['id']}.json")
    assert (cli.data_dir / "data" / "rules" / f"{saved['id']}.json").is_file()


def test_列出规则(cli):
    saved = _save_rule(cli)
    rows = cli.json("data", "rule", "list", "--json")["rules"]
    assert [row["id"] for row in rows] == [saved["id"]]
    assert rows[0]["name"] == "日记标注"
    assert rows[0]["labels"] == 2
    assert rows[0]["batch"] == 20


def test_看一条规则的全文(cli):
    saved = _save_rule(cli)
    rule = cli.json("data", "rule", "show", saved["id"], "--json")
    assert rule["name"] == "日记标注"
    assert rule["source"] == {"kind": "journal", "split": "blank-line"}
    assert rule["batch"] == 20
    assert rule["at"]


def test_规则不存在退3(cli):
    code, payload = cli.error("data", "rule", "show", "rul_NOPE", "--json")
    assert code == 3
    assert payload["error"]["code"] == "NOT_FOUND"


def test_不带stdin退2(cli):
    code, payload = cli.error("data", "rule", "save", "--json")
    assert code == 2
    assert payload["error"]["code"] == "USAGE"


def test_规则校验拦下空名(cli):
    code, payload = cli.error(
        "data", "rule", "save", "--stdin", stdin=json.dumps(dict(RULE_INPUT, name=""))
    )
    assert code == 2
    assert "规则名不能为空" in payload["error"]["message"]


def test_带不存在的id退3(cli):
    code, payload = cli.error(
        "data", "rule", "save", "--stdin", stdin=json.dumps(dict(RULE_INPUT, id="rul_NOPE"))
    )
    assert code == 3
    assert payload["error"]["code"] == "NOT_FOUND"


def test_带已有id覆盖同一条(cli):
    saved = _save_rule(cli)
    updated = _save_rule(cli, id=saved["id"], name="日记标注（改）")

    assert updated["id"] == saved["id"]
    rows = cli.json("data", "rule", "list", "--json")["rules"]
    assert len(rows) == 1
    assert rows[0]["name"] == "日记标注（改）"


def test_任务包为空时列空表(cli):
    assert cli.json("data", "task", "list", "--json") == {"tasks": []}


def test_导入结果并按标签统计(cli, tmp_path):
    export = tmp_path / "export.jsonl"
    export.write_text(
        "\n".join(
            [
                json.dumps({"task": "tsk_1", "unit": "u1", "label": "fact"}),
                json.dumps({"task": "tsk_1", "unit": "u2", "label": "feeling"}),
                json.dumps({"task": "tsk_1", "unit": "u3", "label": "fact"}),
            ]
        )
        + "\n"
    )

    imported = cli.json("data", "result", "import", str(export), "--json")
    assert imported["imported"] == 3
    assert imported["files"] == [str(cli.data_dir / "data" / "results" / "tsk_1.jsonl")]

    tally = cli.json("data", "result", "list", "--json")["tasks"]
    assert len(tally) == 1
    assert tally[0]["task"] == "tsk_1"
    assert tally[0]["total"] == 3
    assert tally[0]["labels"] == {"fact": 2, "feeling": 1}
