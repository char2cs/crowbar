import type { InputTapeDump } from '@/features/terminal/lib/input-tape-dump'
import type { InputTapeEntry } from '@/features/terminal/lib/input-tape-entry'

const CAPACITY = 20_000

export class InputTapeRing {
  private readonly slots: (InputTapeEntry | undefined)[] = new Array<InputTapeEntry | undefined>(
    CAPACITY,
  )
  private start = 0
  private size = 0
  private overwritten = 0

  get dropped(): number {
    return this.overwritten
  }

  push(entry: InputTapeEntry): void {
    if (this.size === CAPACITY) {
      this.slots[this.start] = entry
      this.start = (this.start + 1) % CAPACITY
      this.overwritten += 1
      return
    }
    this.slots[(this.start + this.size) % CAPACITY] = entry
    this.size += 1
  }

  dump(): InputTapeDump {
    const entries = Array.from(
      { length: this.size },
      (_, i) => this.slots[(this.start + i) % CAPACITY] as InputTapeEntry,
    )
    return { dropped: this.overwritten, entries }
  }

  clear(): void {
    this.slots.fill(undefined)
    this.start = 0
    this.size = 0
    this.overwritten = 0
  }
}
