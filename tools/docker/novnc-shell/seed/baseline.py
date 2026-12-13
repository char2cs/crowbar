#!/usr/bin/env python3
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import files
from seedlib import CHECKOUT, SEED_SPACE, add_space, new_thread, note, play

PERF_TURNS = 30


def main():
    files.checkout(CHECKOUT)
    space = add_space(SEED_SPACE, CHECKOUT)
    perf = new_thread(space, f"Perf fixture: {PERF_TURNS} turns")
    for i in range(1, PERF_TURNS + 1):
        play(perf, "#read-run" if i % 2 else f"Turn {i}: tell me something.", space_id=space)
    new_thread(space)
    note(f"  space      {SEED_SPACE} ({space}) at {CHECKOUT}")
    note(f"  thread     Perf fixture: {PERF_TURNS} turns ({perf}), one untitled thread")


if __name__ == "__main__":
    main()
