import os
import sys
import uuid

sys.path.insert(0, "/opt/rig/bin")
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from rigapi import Api
from rigops import Threads

HOME = os.environ["CROWBAR_HOME"]
FIXTURES = os.path.expanduser("~/fixtures")
SEED_SPACE = "Crowbar Seed"
CHECKOUT = f"{HOME}/seed/checkout"
SETTLED_KINDS = ("turn_ended", "turn_failed", "ask", "runner_exited", "prompt_settled")

api = Api()
threads = Threads(api)
report = []


def note(line):
    report.append(line)
    print(line, flush=True)


def add_space(name, path):
    os.makedirs(path, exist_ok=True)
    return api.post("/v1/spaces", {"name": name, "path": path})["id"]


def space_named(name):
    return next(s["id"] for s in api.get("/v1/spaces") if s["name"] == name)


def new_thread(space_id, title=None, parent=None, provider="scripted", folder=None):
    return threads.create(space_id, parent, title, provider, folder)["id"]


def new_folder(space_id, name, parent=None):
    body = {"id": str(uuid.uuid4()), "name": name}
    if parent:
        body["parentId"] = parent
    return api.post(f"/v1/spaces/{space_id}/folders", body)["id"]


def place(space_id, thread_id, folder_id):
    api.patch(f"/v1/spaces/{space_id}/threads/{thread_id}/placement",
              {"parentId": folder_id, "index": 0, "requestId": str(uuid.uuid4())})


def play(thread_id, *scenarios, space_id):
    for s in scenarios:
        text = s if s.startswith(("#", "/")) or " " in s else f"#{s}"
        rows = threads.send(thread_id, text, space_id, timeout=120)
        if not any(r["kind"] in SETTLED_KINDS for r in rows):
            raise RuntimeError(f"{s} on {thread_id} did not settle: {[r['kind'] for r in rows]}")
