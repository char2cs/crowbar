#!/usr/bin/env python3
import json
import os
import sys
import time
import uuid

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from rigapi import Api, ledger

SCENARIOS = os.environ.get("SCRIPTED_SCENARIOS", "/opt/rig/agent/scenarios")
PROVIDER = os.environ.get("RIG_PROVIDER", "scripted")
DEFAULT_SPACE = "Crowbar Seed"
USAGE = """rigops.py scenarios                              the scripted provider's scenarios
rigops.py threads                                every thread: id, space, title
rigops.py new [--space NAME] [--folder <folder-id>] [--title T] [--parent <thread-id>] [--provider P]
rigops.py play <thread-id> <scenario> [args...]  sends "#<scenario> args" and waits for the turn
rigops.py say <thread-id> <text>                 sends a plain prompt
rigops.py asks <thread-id>                       the thread's pending asks and their options
rigops.py answer <thread-id> <option-id> [ask-id]  answers the newest pending ask (or ask-id)
rigops.py stop <thread-id>"""


class Threads:
    def __init__(self, api=None):
        self.api = api or Api()

    def all(self):
        out = []
        for space in self.api.get("/v1/spaces") or []:
            for thread in self.api.get(f"/v1/spaces/{space['id']}/threads") or []:
                out.append(dict(thread, spaceName=space["name"]))
        return out

    def space_of(self, thread_id):
        for thread in self.all():
            if thread["id"] == thread_id:
                return thread["spaceId"]
        raise SystemExit(f"rigops: no thread {thread_id}")

    def create(self, space_id, parent_id=None, title=None, provider=PROVIDER, folder=None):
        body = {"id": str(uuid.uuid4()), "provider": provider}
        if parent_id:
            body["parentThreadId"] = parent_id
        if folder:
            body["folder"] = folder
        got = self.api.post(f"/v1/spaces/{space_id}/threads", body)
        if title:
            self.api.post(f"/v1/spaces/{space_id}/threads/{got['id']}/rename", {"title": title})
        return got

    def rows(self, thread_id, space_id=None):
        return ledger(self.api, thread_id, space_id or self.space_of(thread_id))

    def send(self, thread_id, text, space_id=None):
        space_id = space_id or self.space_of(thread_id)
        before = len(self.rows(thread_id, space_id))
        self.api.post(f"/v1/spaces/{space_id}/threads/{thread_id}/prompts",
                      {"text": text, "clientRequestId": str(uuid.uuid4())})
        return before

    def send_and_settle(self, thread_id, text, space_id=None, timeout=60):
        space_id = space_id or self.space_of(thread_id)
        before = self.send(thread_id, text, space_id)
        return self.settle(thread_id, before, space_id, timeout)

    def settle(self, thread_id, since, space_id, timeout=60):
        deadline = time.time() + timeout
        while time.time() < deadline:
            rows = self.rows(thread_id, space_id)[since:]
            if self.settled(rows):
                return rows
            time.sleep(0.2)
        raise TimeoutError(f"rigops: thread {thread_id} did not settle in {timeout}s")

    @classmethod
    def settled(cls, rows):
        unconsumed = [r for r in rows if r["kind"] == "prompt_settled" and not r["body"].get("consumed", True)]
        exited = [r for r in rows if r["kind"] == "runner_exited" and r["body"].get("reason") != "displaced"]
        ended = [r for r in rows if r["kind"] in ("turn_ended", "turn_failed")]
        return bool(ended or unconsumed or exited or cls.pending(rows))

    @staticmethod
    def pending(rows):
        resolved = {r["body"]["askId"] for r in rows if r["kind"] == "ask_resolved"}
        return [r["body"] for r in rows if r["kind"] == "ask" and r["body"]["askId"] not in resolved]

    def answer(self, thread_id, option_ids, ask_id=None, reason=None, content=None, space_id=None):
        space_id = space_id or self.space_of(thread_id)
        rows = self.rows(thread_id, space_id)
        if not ask_id:
            open_asks = self.pending(rows)
            if not open_asks:
                raise SystemExit(f"rigops: thread {thread_id} has no pending ask")
            ask_id = open_asks[-1]["askId"]
        body = {"optionIds": option_ids}
        if reason:
            body["reason"] = reason
        if content is not None:
            body["content"] = content
        self.api.post(f"/v1/spaces/{space_id}/threads/{thread_id}/choices/{ask_id}/answer", body)
        return len(rows)

    def answer_and_settle(self, thread_id, option_ids, ask_id=None, reason=None, content=None, space_id=None):
        space_id = space_id or self.space_of(thread_id)
        before = self.answer(thread_id, option_ids, ask_id, reason, content, space_id)
        return self.settle(thread_id, before, space_id)

    def stop(self, thread_id, space_id=None):
        space_id = space_id or self.space_of(thread_id)
        self.api.post(f"/v1/spaces/{space_id}/threads/{thread_id}/stop")


def scenarios():
    for name in sorted(os.listdir(SCENARIOS)):
        if name.endswith(".json"):
            with open(os.path.join(SCENARIOS, name)) as f:
                yield name[:-5], json.load(f).get("description", "")


def summary(rows):
    for r in rows:
        b = r.get("body", {})
        detail = b.get("text") or b.get("name") or b.get("status") or b.get("kind") or b.get("reason") or ""
        print(f"{r['seq']:>5} {r['kind']:<16} {str(detail)[:90]!r}")


def new_thread(threads, args):
    opts = {"--space": DEFAULT_SPACE, "--folder": None, "--title": None, "--parent": None, "--provider": PROVIDER}
    for i in range(0, len(args) - 1, 2):
        opts[args[i]] = args[i + 1]
    spaces = threads.api.get("/v1/spaces") or []
    named = [s for s in spaces if s["name"] == opts["--space"]]
    space = (named or spaces or [None])[0]
    if not space:
        raise SystemExit("rigops: no space (rig seed baseline or full)")
    return threads.create(space["id"], opts["--parent"], opts["--title"], opts["--provider"], opts["--folder"])["id"]


def main(argv):
    if not argv:
        print(USAGE)
        return 2
    cmd, args = argv[0], argv[1:]
    if cmd == "scenarios":
        for name, desc in scenarios():
            print(f"#{name:<18} {desc}")
        return 0
    threads = Threads()
    if cmd == "threads":
        for t in threads.all():
            print(f"{t['id']}  {t['spaceName']}  {t.get('title') or '(untitled)'}")
    elif cmd == "new":
        print(new_thread(threads, args))
    elif cmd in ("play", "say"):
        text = f"#{args[1]} {' '.join(args[2:])}".strip() if cmd == "play" else " ".join(args[1:])
        summary(threads.send_and_settle(args[0], text, timeout=int(os.environ.get("RIG_TIMEOUT", "60"))))
    elif cmd == "asks":
        for a in threads.pending(threads.rows(args[0])):
            print(a["askId"], a.get("kind"), a.get("title"), [o["id"] for o in a.get("options", [])])
    elif cmd == "answer":
        summary(threads.answer_and_settle(args[0], args[1].split(","), args[2] if len(args) > 2 else None))
    elif cmd == "stop":
        threads.stop(args[0])
    else:
        print(USAGE)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
