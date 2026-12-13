#!/usr/bin/env python3
import os
import sys
import time

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import files
from seedlib import CHECKOUT, FIXTURES, HOME, SEED_SPACE, add_space, api, new_folder, new_thread, note, place, play, report, space_named, threads
from rigapi import ApiError

SCRIPTED = ("scripted", "scripted-lite")
FILLER_ROWS = 24
LONG_TURNS = 120
ASKS = (
    ("#ask-execute", "allow", {}),
    ("#ask-edit", "suggestion-0", {}),
    ("#ask-mcp", "deny", {"reason": "Not on the docs server, please."}),
    ("#question", "questions", {}),
    ("#question-multi", "questions", {}),
    ("#questions-three", "questions", {}),
    ("#elicit", "accept", {"content": {"title": "Rig page", "priority": 2, "audience": "internal", "notify": True}}),
)


def providers():
    ids = [p["id"] for p in api.get("/v1/providers")]
    order = list(SCRIPTED) + [i for i in ids if i not in SCRIPTED]
    api.put("/v1/providers", {"providers": [{"id": i, "disabled": False, "mcpDisabled": False} for i in order]})
    note(f"  providers  {', '.join(order)}")


def answer_picks(ask, option):
    if option == "questions":
        return [o["id"] for q in ask.get("questions", []) for o in q["options"][:2 if q.get("multi") else 1]]
    ids = [o["id"] for o in ask.get("options", [])]
    return [option if option in ids or not ids else ids[0]]


def resolve_asks(thread, space):
    for scenario, option, extra in ASKS:
        play(thread, scenario, space_id=space)
        pending = threads.pending(threads.rows(thread, space))
        if not pending:
            note(f"  skipped    {scenario}: no ask opened")
            continue
        threads.answer(thread, answer_picks(pending[-1], option), reason=extra.get("reason"),
                       content=extra.get("content"), space_id=space)
    play(thread, "#ask-unknown", space_id=space)


def interrupt(thread, space):
    threads.send(thread, "#working", space, wait=False)
    api.until("a running turn", lambda: any(r["kind"] == "turn_started" for r in threads.rows(thread, space)[-3:]), 30)
    threads.stop(thread, space)


def markers(thread, space):
    play(thread, "#fail-auth", "#fail-limit", "#fail-overloaded", "#fail-other", "#fail-nokind", "#compact", space_id=space)
    api.patch(f"/v1/spaces/{space}/threads/{thread}/selection", {"model": "scripted-small", "effort": "low"})
    play(thread, "After a model and effort change.", space_id=space)
    try:
        api.post(f"/v1/spaces/{space}/threads/{thread}/switch", {"provider": "scripted-lite"})
        play(thread, "After a provider switch.", space_id=space)
        api.post(f"/v1/spaces/{space}/threads/{thread}/switch", {"provider": "scripted"})
    except ApiError as err:
        note(f"  skipped    provider switch: {err}")
    play(thread, "#lose-session", "After the session was lost.", "#exit", space_id=space)
    interrupt(thread, space)


def rich(thread, space):
    play(thread, "#markdown", "#mermaid-open", "#long-reply", space_id=space)
    play(thread, "A long user message that goes on well past sixty characters so the bubble wraps and truncates in lists.",
         "A multi-line message:\nline two\nline three",
         "A **markdown** user message with `code` and a [link](http://127.0.0.1:8088/).", "/review fast", space_id=space)


def ledgers(space):
    tools = new_thread(space, "Ledger: tools of every kind and status")
    play(tools, "#tools", "#read-run", "#edits", "#multi", space_id=space)
    asks = new_thread(space, "Ledger: asks resolved every way")
    resolve_asks(asks, space)
    markered = new_thread(space, "Ledger: markers")
    markers(markered, space)
    play(new_thread(space, "Ledger: notices and telemetry"), "#warning", "#telemetry-40", "#telemetry-90", "#notification", space_id=space)
    play(new_thread(space, "Ledger: subagents, shells, plan"), "#subagents", "#shells", "#plan", space_id=space)
    richest = new_thread(space, "Ledger: rich content")
    rich(richest, space)
    long_thread = new_thread(space, f"Long chat: {LONG_TURNS} turns")
    for i in range(1, LONG_TURNS + 1):
        play(long_thread, f"Turn {i}: tell me something.", space_id=space)
    new_thread(space)
    nested = new_thread(space, "Nested thread", parent=richest)
    play(nested, "A reply inside a nested thread.", space_id=space)
    note("  threads    tools, asks (allowed/grant/denied/answered/form/pending), markers (failed x5, compaction, "
         "model/effort/provider change, session lost, runner exited, interrupted), notices + telemetry, "
         f"subagents/shells/plan, rich content, {LONG_TURNS}-turn thread, untitled, nested thread")


def sidebar(space):
    experiments = new_folder(space, "Experiments")
    archive = new_folder(space, "Archive", experiments)
    for i in range(1, FILLER_ROWS + 1):
        thread = new_thread(space, f"Row {i:02d}: overflow filler")
        if i <= 4:
            place(space, thread, experiments)
        elif i <= 7:
            place(space, thread, archive)
    note(f"  sidebar    folders Experiments/Archive, {FILLER_ROWS} filler threads")


def side_space():
    root = f"{HOME}/seed/side-project"
    files.checkout(root)
    space = add_space("Side Project", root)
    notes = new_folder(space, "Notes")
    for title in ("Side thread A", "Side thread B"):
        thread = new_thread(space, title)
        play(thread, f"Hello from {title}.", space_id=space)
        place(space, thread, notes)
    add_space("Empty Space", f"{HOME}/seed/empty-space")
    note("  spaces     Side Project (2 threads in folder Notes), Empty Space (no threads)")


def fixtures():
    descriptor = open("/opt/rig/agent/scripted.yaml").read().replace("id: scripted\n", "id: uploaded-agent\n", 1) \
        .replace("display_name: Scripted\n", "display_name: Uploaded Agent\n", 1)
    files.write(f"{FIXTURES}/settings/agent-descriptor.yaml", descriptor)
    note(f"  fixtures   {FIXTURES}: drop/, clipboard/, import/ (spare-repo, icon.png), settings/")


def main():
    providers()
    space = space_named(SEED_SPACE)
    files.checkout_kinds(CHECKOUT, f"{HOME}/state")
    files.commit(CHECKOUT, "Checkout fixture: every kind of file")
    note(f"  files      {SEED_SPACE}: every kind of file committed on main")
    ledgers(space)
    sidebar(space)
    side_space()
    fixtures()
    with open(os.path.expanduser("~/.rig/seed-full.txt"), "w") as f:
        f.write("\n".join(report) + "\n")


if __name__ == "__main__":
    t0 = time.time()
    main()
    print(f"full profile built in {time.time() - t0:.0f}s")
