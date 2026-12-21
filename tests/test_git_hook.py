"""git hook：在临时仓里装、查、卸，改的是临时仓的配置，不动本仓。"""

import json
import shutil
import subprocess

import pytest
from support import git


@pytest.fixture()
def repo(tmp_path):
    if shutil.which("git") is None:
        pytest.skip("未找到 git")

    path = tmp_path / "repo"
    path.mkdir()
    subprocess.run(["git", "init", "-q", str(path)], check=True)
    hooks = path / ".githooks"
    hooks.mkdir()
    script = hooks / "pre-commit"
    script.write_text("#!/bin/sh\nexit 0\n")
    script.chmod(0o755)
    return path


def test_装上之后status一致再卸掉(cli, repo):
    before = cli.run("git", "hook", "status", "--root", str(repo), "--json")
    assert before.returncode == 1
    status = json.loads(before.stdout)
    assert status["ok"] is False
    assert status["repos"][0]["state"] == "unset"
    assert status["hooks"].endswith(".githooks")

    installed = cli.ok("git", "hook", "install", "--root", str(repo), "--json")
    payload = json.loads(installed.stdout)
    assert payload["installed"] == ["."]
    assert payload["skipped"] == []

    after = cli.json("git", "hook", "status", "--root", str(repo), "--json")
    assert after["ok"] is True
    assert after["repos"][0]["path"] == "."
    assert git(repo, "config", "--get", "core.hooksPath").strip().endswith(".githooks")

    uninstalled = cli.json("git", "hook", "uninstall", "--root", str(repo), "--json")
    assert uninstalled["removed"] == ["."]
    assert uninstalled["kept"] == []

    final = cli.run("git", "hook", "status", "--root", str(repo), "--json")
    assert final.returncode == 1
    assert json.loads(final.stdout)["repos"][0]["state"] == "unset"


def test_没有钩子目录时报用法错(cli, tmp_path):
    path = tmp_path / "without-hooks"
    path.mkdir()
    subprocess.run(["git", "init", "-q", str(path)], check=True)

    completed = cli.run("git", "hook", "install", "--root", str(path))
    assert completed.returncode == 2
    assert ".githooks" in completed.stderr


def test_不在git仓里时报用法错(cli, tmp_path):
    path = tmp_path / "plain"
    path.mkdir()

    completed = cli.run("git", "hook", "status", "--root", str(path))
    assert completed.returncode == 2
    assert "不在 Git 仓里" in completed.stderr
