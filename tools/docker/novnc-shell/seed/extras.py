#!/usr/bin/env python3
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import files
from seedlib import CHECKOUT, HOME, SEED_SPACE, add_space, new_thread, note, play, space_named

README = """# Pricing

How the checkout prices a cart.

| Function | Input | Output | Notes |
| :------- | :---- | -----: | :---- |
| `roundPrice` | cents | cents | rounds half up |
| `applyTax` | cents, rate | cents | added on this branch |
| `cartTotal` | items | cents | 0 for an empty cart |

```ts
import { roundPrice } from './src/pricing'
console.log(roundPrice(1999.5))
```

```mermaid
flowchart LR
  Cart --> cartTotal --> applyTax --> roundPrice
```
"""


def main():
    space = space_named(SEED_SPACE)
    files.write(f"{CHECKOUT}/README.md", README)
    files.write(f"{CHECKOUT}/.gitignore", ".env\n")
    files.write(f"{CHECKOUT}/.env.example", "API_TOKEN=\nDEBUG=0\n")
    files.commit(CHECKOUT, "README table, .env.example")
    files.write(f"{CHECKOUT}/.env", "API_TOKEN=rig-not-a-secret\nDEBUG=1\n")
    note(f"  files      {SEED_SPACE}: README.md (table, ts fence, mermaid), .env (ignored), .env.example")

    rich = new_thread(space, "Rich markdown: table, code, mermaid")
    play(rich, "#markdown", space_id=space)
    note(f"  thread     Rich markdown: table, code, mermaid ({rich})")

    side_root = f"{HOME}/seed/side-project"
    files.checkout(side_root)
    side = add_space("Side Project", side_root)
    for title in ("Side thread A", "Side thread B"):
        play(new_thread(side, title), f"Hello from {title}.", space_id=side)
    note("  spaces     Crowbar Seed, Side Project (2 threads)")
    with open(os.path.expanduser("~/.rig/seed-extras.txt"), "w") as f:
        f.write(f"rich_thread={rich}\nspace={space}\n")


if __name__ == "__main__":
    main()
