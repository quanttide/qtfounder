"""agent：Skill 写法检查与命令覆盖关系。

嵌入的 Skill 随构建来源变化，所以写法标准与命令关系都靠显式传 `--rules`，
断言的是契约判出来的结果，不是某次构建塞进了什么。
"""


def _write_skill(tree, name, description, body="正文。"):
    directory = tree / name
    directory.mkdir(parents=True)
    (directory / "SKILL.md").write_text(
        f"---\nname: {name}\ndescription: {description}\n---\n\n# {name}\n\n{body}\n"
    )
    return directory


def test_写法不达标的skill退1(cli, contract_path, tmp_path):
    tree = tmp_path / "skills"
    _write_skill(tree, "demo", "演示用的 Skill。")

    completed = cli.run("agent", "skill", "lint", str(tree), "--rules", str(contract_path))
    assert completed.returncode == 1, completed.stderr
    assert str(tree) in completed.stdout
    assert "待改" in completed.stdout


def test_要查的目录不存在退2(cli, contract_path, tmp_path):
    completed = cli.run(
        "agent", "skill", "lint", str(tmp_path / "nope"), "--rules", str(contract_path)
    )
    assert completed.returncode == 2
    assert "目录不存在" in completed.stderr


def test_契约文件不存在退2(cli, tmp_path):
    completed = cli.run("agent", "relation", "--rules", str(tmp_path / "nope.toml"))
    assert completed.returncode == 2
    assert "不存在" in completed.stderr


def test_relation按契约报skill与未覆盖命令组(cli, contract_path):
    payload = cli.json("agent", "relation", "--rules", str(contract_path), "--json")
    assert set(payload) == {"skills", "uncovered"}
    assert isinstance(payload["skills"], list)
    assert isinstance(payload["uncovered"], list)


def test_skill_list给出安装位置或说明没嵌技能(cli, tmp_path):
    completed = cli.ok("agent", "skill", "list", "--root", str(tmp_path))
    assert completed.stdout.strip()
