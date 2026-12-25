"""provider：探活、发版验收、家庭记忆 REST 的端到端行为。

服务跑在随机端口上，缺省纯内存；需要落盘的用例用 `launch_provider` 传
`QTFOUNDER_STORE=file` 与 `QTFOUNDER_STORE_PATH`（与线上 OSS 同一套 storage 接口）。家庭接口要求身份，夹具起本地身份云 mock，
带 `Authorization` 头即可通过；`/me` 同样回查身份云，不在离线端到端范围内。
"""

from support import http_json

AUTH_HEADERS = {"Authorization": "Bearer qtpat_e2e"}


def authed_json(base_url, method, path, body=None):
    """家庭接口都要带身份头：统一从这里进。"""
    return http_json(base_url, method, path, body, headers=AUTH_HEADERS)


def test_healthz不依赖上游(provider):
    status, _headers, payload = http_json(provider, "GET", "/healthz")
    assert status == 200
    assert payload == {"status": "ok"}


def test_version是发版验收口(provider):
    status, _, payload = http_json(provider, "GET", "/version")
    assert status == 200
    assert payload["version"]


def test_家庭接口无凭据是401(provider):
    status, headers, payload = http_json(provider, "GET", "/family/families")
    assert status == 401
    assert payload["error"]["code"] == "authorization_required"
    assert any(key.lower() == "www-authenticate" for key in headers)


def test_天气接口需身份并给出穿衣建议(provider):
    status, _, payload = http_json(provider, "GET", "/weather/today")
    assert status == 401
    assert payload["error"]["code"] == "authorization_required"

    status, _, payload = authed_json(provider, "GET", "/weather/today")
    assert status == 200
    assert payload["location"] == "上海"
    assert payload["weather"]["tempMax"] == 7.9
    assert payload["weather"]["description"] == "毛毛雨"
    assert "带伞" in payload["advice"]["items"]
    assert payload["stale"] is False


def test_新建家庭时补齐空集合(provider):
    status, headers, family = authed_json(
        provider, "POST", "/family/families", {"name": "晨光家", "members": ["阿明"]}
    )
    assert status == 201
    assert headers["Location"] == "/family/families/" + family["id"]
    assert family["id"].startswith("fam_")
    assert family["name"] == "晨光家"
    assert family["members"] == ["阿明"]
    assert family["locations"] == []
    assert family["rooms"] == []
    assert family["areaRules"] == {}
    assert family["remindDeadline"] is False
    assert family["remindLocation"] is False
    assert family["remindWeather"] is False


def test_列出家庭带计数(provider):
    created = authed_json(provider, "POST", "/family/families", {"name": "晨光家"})[2]
    status, _, payload = authed_json(provider, "GET", "/family/families")
    assert status == 200
    assert payload["count"] == 1
    assert payload["families"][0]["id"] == created["id"]


def test_取单个家庭与不存在的404(provider):
    created = authed_json(provider, "POST", "/family/families", {"name": "晨光家"})[2]

    status, _, family = authed_json(provider, "GET", "/family/families/" + created["id"])
    assert status == 200
    assert family["name"] == "晨光家"

    status, _, payload = authed_json(provider, "GET", "/family/families/fam_missing")
    assert status == 404
    assert payload["error"]["code"] == "not_found"


def test_空名与重复id各自换算成400与409(provider):
    status, _, payload = authed_json(provider, "POST", "/family/families", {"name": " "})
    assert status == 400
    assert payload["error"]["code"] == "invalid_request"

    authed_json(provider, "POST", "/family/families", {"id": "fam_x", "name": "甲"})
    status, _, payload = authed_json(
        provider, "POST", "/family/families", {"id": "fam_x", "name": "乙"}
    )
    assert status == 409
    assert payload["error"]["code"] == "conflict"


def test_部分更新只动给了的字段(provider):
    created = authed_json(provider, "POST", "/family/families", {"name": "晨光家"})[2]

    status, _, patched = authed_json(
        provider,
        "PUT",
        "/family/families/" + created["id"],
        {"name": "新名", "members": ["乙", "丙"], "remindDeadline": True, "remindWeather": True},
    )
    assert status == 200
    assert patched["name"] == "新名"
    assert patched["members"] == ["乙", "丙"]
    assert patched["remindDeadline"] is True
    assert patched["remindWeather"] is True
    assert patched["locations"] == []

    status, _, payload = authed_json(provider, "PUT", "/family/families/fam_missing", {"name": "x"})
    assert status == 404
    assert payload["error"]["code"] == "not_found"


def test_事件落时间线并自动补时间(provider):
    created = authed_json(provider, "POST", "/family/families", {"name": "晨光家"})[2]
    path = "/family/families/" + created["id"] + "/events"

    status, _, event = authed_json(provider, "POST", path, {"text": "取回快递"})
    assert status == 201
    assert event["text"] == "取回快递"
    assert event["t"]

    status, _, payload = authed_json(provider, "GET", path)
    assert status == 200
    assert payload["familyId"] == created["id"]
    assert payload["count"] == 1
    assert payload["events"][0]["text"] == "取回快递"

    status, _, payload = authed_json(
        provider, "POST", "/family/families/fam_missing/events", {"text": "x"}
    )
    assert status == 404
    assert payload["error"]["code"] == "not_found"

    status, _, payload = authed_json(provider, "POST", path, {"text": "  "})
    assert status == 400
    assert payload["error"]["code"] == "invalid_request"


def test_删掉家庭后再取是404(provider):
    created = authed_json(provider, "POST", "/family/families", {"name": "晨光家"})[2]
    path = "/family/families/" + created["id"]

    status, _, payload = authed_json(provider, "DELETE", path)
    assert status == 204
    assert payload is None

    status, _, payload = authed_json(provider, "GET", path)
    assert status == 404


def test_家庭快照跨重启还在(launch_provider, tmp_path):
    data_dir = tmp_path / "data"

    first = launch_provider(
        QTFOUNDER_STORE="file", QTFOUNDER_STORE_PATH=str(data_dir)
    )
    created = authed_json(first.base_url, "POST", "/family/families", {"name": "晨光家"})[2]
    assert (data_dir / "families.json").is_file()
    first.stop()

    second = launch_provider(
        QTFOUNDER_STORE="file", QTFOUNDER_STORE_PATH=str(data_dir)
    )
    status, _, payload = authed_json(second.base_url, "GET", "/family/families")
    assert status == 200
    assert payload["count"] == 1
    assert payload["families"][0]["id"] == created["id"]
