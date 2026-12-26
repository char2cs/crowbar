#!/usr/bin/env python3
import http.client
import json
import socket
import subprocess
import sys
import time

USAGE = "usage: rigapi.py <METHOD> <path> [json-body | @file] | rigapi.py ledger <thread-id>"


def socket_path():
    raw = subprocess.run(["/opt/crowbar/crowbar-api.real", "paths"], capture_output=True, text=True, check=True).stdout
    return json.loads(raw)["socket"]


class UnixConnection(http.client.HTTPConnection):
    def __init__(self, path, timeout=60):
        super().__init__("localhost", timeout=timeout)
        self.path = path

    def connect(self):
        self.sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        self.sock.settimeout(self.timeout)
        self.sock.connect(self.path)


class ApiError(Exception):
    def __init__(self, status, envelope):
        super().__init__(f"{status} {envelope.get('code', '')}: {envelope.get('error', envelope)}")
        self.status = status
        self.envelope = envelope


class Api:
    def __init__(self, sock=None):
        self.sock = sock or socket_path()

    def call(self, method, path, body=None, headers=None, raw=False):
        conn = UnixConnection(self.sock)
        hdrs = dict(headers or {})
        data = None
        if body is not None:
            if isinstance(body, (bytes, str)):
                data = body.encode() if isinstance(body, str) else body
                hdrs.setdefault("Content-Type", "application/yaml")
            else:
                data = json.dumps(body).encode()
                hdrs["Content-Type"] = "application/json"
        conn.request(method, path, body=data, headers=hdrs)
        resp = conn.getresponse()
        payload = resp.read()
        conn.close()
        if raw:
            return resp.status, payload
        if not payload.strip():
            if resp.status >= 400:
                raise ApiError(resp.status, {})
            return None
        envelope = json.loads(payload)
        if resp.status >= 400 or envelope.get("success") is False:
            raise ApiError(resp.status, envelope)
        return envelope.get("data")

    def get(self, path):
        return self.call("GET", path)

    def post(self, path, body=None, **kw):
        return self.call("POST", path, body if body is not None else {}, **kw)

    def patch(self, path, body):
        return self.call("PATCH", path, body)

    def put(self, path, body):
        return self.call("PUT", path, body)

    def delete(self, path):
        return self.call("DELETE", path)

    def until(self, what, probe, timeout=60, every=0.25):
        deadline = time.time() + timeout
        while time.time() < deadline:
            got = probe()
            if got:
                return got
            time.sleep(every)
        raise TimeoutError(f"rigapi: timed out waiting for {what}")

    def healthy(self, timeout=60):
        def probe():
            try:
                return (self.get("/v1/health") or {}).get("status") == "ok"
            except (OSError, ApiError, ValueError):
                return False
        return self.until("a healthy daemon", probe, timeout, 0.2)


ROWS_BEFORE = 2**53
ROWS_PAGE_BYTES = 1 << 20


def thread_space(api, thread_id):
    for space in api.get("/v1/spaces") or []:
        for thread in api.get(f"/v1/spaces/{space['id']}/threads") or []:
            if thread["id"] == thread_id:
                return space["id"]
    raise ApiError(404, {"error": f"no thread {thread_id}"})


def ledger(api, thread_id, space_id=None):
    prefix = f"/v1/spaces/{space_id or thread_space(api, thread_id)}/threads/{thread_id}/rows"
    rows, before = [], ROWS_BEFORE
    while True:
        page = api.get(f"{prefix}?before={before}&bytes={ROWS_PAGE_BYTES}")
        rows = page["rows"] + rows
        if not page["more"]:
            return rows
        before = page["from"]


def main(argv):
    if len(argv) < 2:
        print(USAGE, file=sys.stderr)
        return 2
    if argv[0] == "ledger":
        for row in ledger(Api(), argv[1]):
            print(json.dumps(row))
        return 0
    method, path = argv[0].upper(), argv[1]
    body = None
    if len(argv) > 2:
        arg = argv[2]
        if arg.startswith("@"):
            with open(arg[1:], "rb") as f:
                body = f.read()
        else:
            body = json.loads(arg)
    try:
        data = Api().call(method, path, body)
    except ApiError as err:
        print(f"rigapi: {err}", file=sys.stderr)
        return 1
    if data is not None:
        print(json.dumps(data, indent=2))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
