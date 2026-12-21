"""infra：订阅表的增删查与派发。表落在隔离的数据目录里。"""


def test_登记订阅并列出(cli):
    cli.ok("infra", "add", "nightly", "--every", "0 3 * * *", "--run", "true")
    payload = cli.json("infra", "list", "--json")

    assert payload["path"] == str(cli.data_dir / "infra" / "subscriptions.json")
    subscription = payload["subscriptions"][0]
    assert subscription["name"] == "nightly"
    assert subscription["trigger"] == {"kind": "every", "spec": "0 3 * * *"}
    assert subscription["enabled"] is True


def test_emit给出驱动方那一行(cli):
    cli.ok("infra", "add", "nightly", "--every", "0 3 * * *", "--run", "true")
    result = cli.ok("infra", "emit", "nightly")
    assert "qtfounder infra run nightly" in result.stdout


def test_run返回被跑命令的退出码(cli):
    cli.ok("infra", "add", "boom", "--on", "evt", "--run", "exit 7")
    assert cli.run("infra", "run", "boom").returncode == 7


def test_fire跑所有盯这个事件的订阅(cli):
    cli.ok("infra", "add", "on-evt", "--on", "evt", "--run", "true")
    assert cli.run("infra", "fire", "evt").returncode == 0


def test_同名订阅不重复登记(cli):
    cli.ok("infra", "add", "nightly", "--every", "1d", "--run", "true")
    completed = cli.run("infra", "add", "nightly", "--every", "1d", "--run", "true")
    assert completed.returncode == 2
    assert "已有同名订阅" in completed.stderr


def test_on与every只能给一个(cli):
    completed = cli.run("infra", "add", "x", "--on", "e", "--every", "1d", "--run", "true")
    assert completed.returncode == 2


def test_必须给一种触发(cli):
    completed = cli.run("infra", "add", "x", "--run", "true")
    assert completed.returncode == 2
    assert "二选一" in completed.stderr


def test_删掉订阅再删报未找到(cli):
    cli.ok("infra", "add", "nightly", "--every", "1d", "--run", "true")
    assert "删了订阅" in cli.ok("infra", "remove", "nightly").stdout

    again = cli.run("infra", "remove", "nightly")
    assert again.returncode == 3
    assert "没有订阅" in again.stderr
