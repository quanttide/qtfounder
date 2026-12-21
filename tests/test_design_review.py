"""design review：字号与主按钮的数字面，命中有缺陷退 1。

十二条原则的全文来自随二进制嵌入的 design-review Skill，本仓没有 `skills/`
时 `design principles` 会退 2 并说明原因，所以这里只测自成一体的走查。
"""

BAD_HTML = """<style>
.bad { font-size: 10px; }
</style>
<button class="primary">提交</button>
<button class="primary">取消</button>
"""

GOOD_HTML = """<style>
body { font-size: 16px; }
</style>
<button class="primary">提交</button>
"""


def _write(directory, name, text):
    path = directory / name
    path.write_text(text)
    return path


def test_命中字号缺陷与多个主按钮时退1(cli, tmp_path):
    pages = tmp_path / "pages"
    pages.mkdir()
    _write(pages, "bad.html", BAD_HTML)

    completed = cli.run("design", "review", str(pages))
    assert completed.returncode == 1
    assert "缺陷" in completed.stdout
    assert "最小 10.0px" in completed.stdout
    assert "主行动唯一" in completed.stdout


def test_干净交付物退0(cli, tmp_path):
    pages = tmp_path / "clean"
    pages.mkdir()
    file = _write(pages, "good.html", GOOD_HTML)

    payload = cli.json("design", "review", str(file), "--json")
    assert payload["findings"] == []
    assert payload["files"][0]["min_px"] == 16
    assert payload["files"][0]["primaries"] == 1


def test_目录里没有html不算命中(cli, tmp_path):
    empty = tmp_path / "empty"
    empty.mkdir()
    completed = cli.ok("design", "review", str(empty))
    assert "没有 HTML 文件" in completed.stdout


def test_走查跳过node_modules(cli, tmp_path):
    tree = tmp_path / "nested"
    (tree / "node_modules").mkdir(parents=True)
    _write(tree / "node_modules", "bad.html", BAD_HTML)

    completed = cli.ok("design", "review", str(tree))
    assert "没有 HTML 文件" in completed.stdout
