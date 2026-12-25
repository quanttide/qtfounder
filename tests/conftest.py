"""端到端测试的公共夹具。

被测对象是构建出来的二进制：CLI（`cargo build`）与 provider（`go build`）。
每条用例一份隔离的数据目录与 HOME，跑完不动开发者的本机状态。
"""

from __future__ import annotations

import json
import os
import shutil
import socket
import subprocess
import threading
import time
import urllib.request
from collections.abc import Callable, Iterator
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

import pytest

REPO_ROOT = Path(__file__).resolve().parents[1]
CLI_DIR = REPO_ROOT / "src" / "cli"
PROVIDER_DIR = REPO_ROOT / "src" / "provider"
CONTRACT_PATH = CLI_DIR / "src" / "agent" / "default-contract.toml"


def _require(tool: str) -> None:
    if shutil.which(tool) is None:
        pytest.skip(f"未找到 {tool}：端到端测试要本机工具链")


@pytest.fixture(scope="session")
def repo_root() -> Path:
    """仓根：用例要读仓里的契约等文件时用它，不靠相对路径猜。"""
    return REPO_ROOT


@pytest.fixture(scope="session")
def contract_path() -> Path:
    """Agent 契约：`lint` 与 `relation` 缺省逐级往上找，测试里显式传 `--rules`。"""
    return CONTRACT_PATH


# ---------- CLI ----------


@pytest.fixture(scope="session")
def qtfounder_bin() -> Path:
    """构建 CLI（debug），整轮只构建一次；源码没动时 cargo 自己增量。"""
    _require("cargo")
    completed = subprocess.run(
        ["cargo", "build", "--quiet"],
        cwd=str(CLI_DIR),
        capture_output=True,
        text=True,
        check=False,
    )
    if completed.returncode != 0:
        pytest.fail("cargo build 失败：\n" + (completed.stderr or completed.stdout))
    binary = CLI_DIR / "target" / "debug" / "qtfounder"
    if not binary.is_file():
        pytest.fail(f"cargo build 通过但找不到二进制：{binary}")
    return binary


class Cli:
    """一次 CLI 调用的运行器：环境隔离，stdout/stderr 都按文本拿。"""

    def __init__(self, binary: Path, data_dir: Path, home: Path, cwd: Path) -> None:
        self.binary = binary
        self.data_dir = data_dir
        self.home = home
        self.cwd = cwd

    def env(self, extra: dict | None = None) -> dict:
        # 基础变量照本机继承，但剥掉 QTFOUNDER_* 与 GIT_*：
        # 前者会被被测程序读走，后者会让 `git -C` 跑回别的仓。
        env = {
            key: value
            for key, value in os.environ.items()
            if not key.startswith(("QTFOUNDER_", "GIT_"))
        }
        env.update(
            HOME=str(self.home),
            QTFOUNDER_DATA=str(self.data_dir),
            XDG_DATA_HOME=str(self.home / ".xdg"),
        )
        if extra:
            env.update(extra)
        return env

    def run(
        self,
        *args: str,
        stdin: str | None = None,
        cwd: Path | None = None,
        env: dict | None = None,
    ) -> subprocess.CompletedProcess:
        return subprocess.run(
            [str(self.binary), *args],
            cwd=str(cwd or self.cwd),
            input=stdin,
            capture_output=True,
            text=True,
            env=self.env(env),
            check=False,
        )

    def ok(self, *args: str, **kwargs) -> subprocess.CompletedProcess:
        completed = self.run(*args, **kwargs)
        assert completed.returncode == 0, (
            f"命令应成功却退了 {completed.returncode}：{' '.join(args)}\n"
            f"stdout：{completed.stdout}\nstderr：{completed.stderr}"
        )
        return completed

    def json(self, *args: str, **kwargs):
        return json.loads(self.ok(*args, **kwargs).stdout)

    def error(self, *args: str, **kwargs) -> tuple:
        """预期失败：回 `(退出码, 错误信封或 None)`，信封只在 JSON 错误面的命令上有。"""
        completed = self.run(*args, **kwargs)
        assert completed.returncode != 0, (
            f"命令应失败却成功了：{' '.join(args)}\nstdout：{completed.stdout}"
        )
        try:
            payload = json.loads(completed.stderr)
        except json.JSONDecodeError:
            payload = None
        return completed.returncode, payload


@pytest.fixture()
def cli(tmp_path: Path, qtfounder_bin: Path) -> Cli:
    data_dir = tmp_path / "data"
    home = tmp_path / "home"
    data_dir.mkdir()
    home.mkdir()
    return Cli(qtfounder_bin, data_dir, home, tmp_path)


# ---------- provider ----------


class _IdentityMockHandler(BaseHTTPRequestHandler):
    """本地身份云 mock：/qtcloud-auth/userinfo 认 Bearer 头就回固定账号。"""

    def do_GET(self) -> None:  # noqa: N802
        if self.path == "/qtcloud-auth/userinfo" and self.headers.get("Authorization"):
            status, payload = 200, {"sub": "sub-e2e", "username": "tester", "nickname": "端到端测试"}
        else:
            status, payload = 401, {"error": "invalid_token"}
        body = json.dumps(payload).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *_args) -> None:
        return


class _WeatherMockHandler(BaseHTTPRequestHandler):
    """本地 Open-Meteo mock：/v1/forecast 回一份固定当日天气。"""

    def do_GET(self) -> None:  # noqa: N802
        if self.path.startswith("/v1/forecast"):
            status = 200
            payload = {
                "daily": {
                    "time": ["2026-12-25"],
                    "temperature_2m_max": [7.9],
                    "temperature_2m_min": [1.5],
                    "precipitation_probability_max": [100],
                    "wind_speed_10m_max": [19.6],
                    "uv_index_max": [4.0],
                    "weather_code": [55],
                }
            }
        else:
            status, payload = 404, {"error": "not_found"}
        body = json.dumps(payload).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *_args) -> None:
        return


@pytest.fixture(scope="session")
def mock_identity_url() -> Iterator[str]:
    """本机起一个身份云 mock：provider 的 /family 鉴权不再打真实上游。"""
    server = ThreadingHTTPServer(("127.0.0.1", 0), _IdentityMockHandler)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    try:
        yield f"http://127.0.0.1:{server.server_address[1]}"
    finally:
        server.shutdown()
        server.server_close()


@pytest.fixture(scope="session")
def mock_weather_url() -> Iterator[str]:
    """本机起一个 Open-Meteo mock：天气接口不再请求真实上游。"""
    server = ThreadingHTTPServer(("127.0.0.1", 0), _WeatherMockHandler)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    try:
        yield f"http://127.0.0.1:{server.server_address[1]}"
    finally:
        server.shutdown()
        server.server_close()


def _free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.bind(("127.0.0.1", 0))
        return int(sock.getsockname()[1])


class Provider:
    """跑起来的一个 provider 进程；`start` 探到 `/healthz` 才返回。"""

    def __init__(self, binary: Path, env: dict | None = None) -> None:
        self.binary = binary
        self.extra_env = dict(env or {})
        self.process: subprocess.Popen | None = None
        self.base_url = ""

    def start(self, timeout: float = 10.0) -> Provider:
        address = f"127.0.0.1:{_free_port()}"
        env = {key: value for key, value in os.environ.items() if not key.startswith("QTFOUNDER_")}
        env.update(self.extra_env)
        env["QTFOUNDER_ADDR"] = address
        self.process = subprocess.Popen(
            [str(self.binary)],
            env=env,
            stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT,
            text=True,
        )
        self.base_url = f"http://{address}"

        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            if self.process.poll() is not None:
                break
            try:
                with urllib.request.urlopen(self.base_url + "/healthz", timeout=1) as response:
                    if response.status == 200:
                        return self
            except OSError:
                pass
            time.sleep(0.1)

        output = self._terminate_and_read()
        raise RuntimeError(f"provider 没通过 /healthz。输出：\n{output}")

    def _terminate_and_read(self) -> str:
        process, self.process = self.process, None
        if process is None:
            return ""
        if process.poll() is None:
            process.terminate()
        try:
            process.wait(timeout=5)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait(timeout=5)
        output = ""
        if process.stdout is not None:
            output = process.stdout.read() or ""
            process.stdout.close()
        return output

    def stop(self) -> None:
        self._terminate_and_read()


@pytest.fixture(scope="session")
def provider_bin(tmp_path_factory) -> Path:
    """构建 provider，整轮只构建一次。"""
    _require("go")
    output_dir = tmp_path_factory.mktemp("provider")
    binary = output_dir / "qtfounder-provider"
    completed = subprocess.run(
        ["go", "build", "-o", str(binary), "./cmd/server"],
        cwd=str(PROVIDER_DIR),
        capture_output=True,
        text=True,
        check=False,
    )
    if completed.returncode != 0:
        pytest.fail("go build 失败：\n" + (completed.stderr or completed.stdout))
    return binary


@pytest.fixture()
def provider(provider_bin: Path, mock_identity_url: str, mock_weather_url: str) -> Iterator[str]:
    """纯内存的 provider：缺省不落盘，每条用例一个干净的服务。"""
    env = {
        "QTFOUNDER_API_BASE_URL": mock_identity_url,
        "QTFOUNDER_WEATHER_API_BASE_URL": mock_weather_url,
    }
    server = Provider(provider_bin, env).start()
    try:
        yield server.base_url
    finally:
        server.stop()


@pytest.fixture()
def launch_provider(
    provider_bin: Path, mock_identity_url: str, mock_weather_url: str
) -> Iterator[Callable[..., Provider]]:
    """需要自定义环境变量或重启的用例用它：`launch(**env)` 回 Provider 实例。"""
    servers: list[Provider] = []

    def launch(**env: str) -> Provider:
        defaults = {
            "QTFOUNDER_API_BASE_URL": mock_identity_url,
            "QTFOUNDER_WEATHER_API_BASE_URL": mock_weather_url,
        }
        defaults.update(env)
        server = Provider(provider_bin, defaults).start()
        servers.append(server)
        return server

    try:
        yield launch
    finally:
        for server in servers:
            server.stop()
