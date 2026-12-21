"""CLI 入口的冒烟：没有子命令、`--version`、`--help`、未知子命令。"""

COMMAND_GROUPS = ("product", "data", "execute", "infra", "agent", "git", "audit", "design")


def test_没有子命令时给接入提示(cli):
    result = cli.ok()
    assert "qtfounder：" in result.stdout
    assert "暂无子命令" in result.stdout


def test_version走clap的版本输出(cli):
    result = cli.ok("--version")
    assert result.stdout.startswith("qtfounder ")
    assert result.stdout.split()[1]


def test_help列出全部命令组(cli):
    result = cli.ok("--help")
    for group in COMMAND_GROUPS:
        assert group in result.stdout


def test_未知子命令退2(cli):
    completed = cli.run("nope")
    assert completed.returncode == 2
    assert "unrecognized subcommand" in completed.stderr


def test_缺参数退2(cli):
    completed = cli.run("infra", "add")
    assert completed.returncode == 2
