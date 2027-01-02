import json
import pathlib
import sqlite3
import sys

home, chat, calls, letters = sys.argv[1], sys.argv[2], int(sys.argv[3]), int(sys.argv[4])
STARTED_MICROS = 1_790_000_000_000_000
STEP_MICROS = 1_000

bodies = [
    ("user_message", "", {"requestId": "q", "text": "go", "origin": "crowbar", "delivery": "type"}),
    ("turn_started", "T1", {"requestId": "q", "provider": "test"}),
]
for call in range(calls):
    told = {"toolId": str(call), "name": "Bash", "kind": "execute", "phase": "post", "output": "x" * 1_500}
    bodies.append(("tool_call", "T1", told))
bodies.append(("assistant_text", "T1", {"messageId": "m", "index": -1, "text": "y" * letters}))
bodies.append(("turn_ended", "T1", {"status": "done"}))

rows = [
    (chat, seq, kind, turn, "", STARTED_MICROS + seq * STEP_MICROS, json.dumps(body).encode())
    for seq, (kind, turn, body) in enumerate(bodies, start=1)
]
database = next(pathlib.Path(home).rglob("agents.db"))
with sqlite3.connect(database, timeout=10) as db:
    db.executemany("insert into chat_ledger values (?, ?, ?, ?, ?, ?, ?)", rows)
    db.execute("insert or replace into chat_ledger_heads values (?, ?, 0)", (chat, len(rows)))
print(len(rows))
