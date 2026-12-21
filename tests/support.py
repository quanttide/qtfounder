"""端到端测试的小工具：发 JSON 请求、跑 Git 命令。

夹具在 `conftest.py`，这里只放不依赖夹具的函数，供各用例直接 import。
"""

from __future__ import annotations

import json
import subprocess
import urllib.error
import urllib.request
from pathlib import Path
from typing import Any


def http_json(
    base_url: str,
    method: str,
    path: str,
    body: Any | None = None,
    headers: dict | None = None,
) -> tuple:
    """发一个 JSON 请求，回 `(状态码, 响应头, 解析后的 JSON 或 None)`。

    4xx/5xx 也照常返回：错误信封本身就是要断言的内容。
    """
    request_headers = dict(headers or {})
    data = None
    if body is not None:
        data = json.dumps(body).encode("utf-8")
        request_headers["Content-Type"] = "application/json"

    request = urllib.request.Request(base_url + path, data=data, method=method, headers=request_headers)
    try:
        with urllib.request.urlopen(request, timeout=5) as response:
            return response.status, dict(response.headers), _decode(response.read())
    except urllib.error.HTTPError as error:
        return error.code, dict(error.headers), _decode(error.read())


def _decode(raw: bytes) -> Any | None:
    text = raw.decode("utf-8")
    return json.loads(text) if text.strip() else None


def git(repo: Path, *args: str) -> str:
    """在临时仓里跑一条 git 命令，失败就带着 stderr 抛出来。"""
    completed = subprocess.run(
        ["git", "-C", str(repo), *args],
        capture_output=True,
        text=True,
        check=False,
    )
    if completed.returncode != 0:
        raise RuntimeError(f"git {' '.join(args)} 失败：{completed.stderr.strip()}")
    return completed.stdout
