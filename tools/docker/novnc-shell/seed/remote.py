#!/usr/bin/env python3
import glob
import os
import sys

here = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, here)
sys.path.insert(0, "/opt/rig/bin")
import files
from rigapi import Api
from rigops import Threads


def main(name="Remote Project", root=os.path.expanduser("~/remote-host/remote-app")):
    repo_name = os.path.basename(root)
    api = Api()
    api.healthy(30)
    for d in sorted(glob.glob("/opt/rig/agent/*.yaml")):
        with open(d, "rb") as f:
            api.post("/v1/providers/descriptors", f.read())
    if not os.path.isdir(f"{root}/.git"):
        os.makedirs(root, exist_ok=True)
        files.git(root, "init", "-q", "-b", "main")
        files.write(f"{root}/README.md", f"# {repo_name}\n\nA repo that lives on the paired host ({name}).\n")
        files.write(f"{root}/src/main.ts", "export const where = 'remote';\n")
        files.commit(root, "Initial commit")
    space = api.post("/v1/spaces", {"name": name, "path": root})
    Threads(api).create(space["id"], title="Thread on the remote host")
    print(f"remote seeded: space {name} at {repo_name}, one thread")


if __name__ == "__main__":
    main(*sys.argv[1:3])
