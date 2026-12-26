const HELD_CHARS = 4_000_000

const costOf = (source: string, text: string | null) => source.length + (text?.length ?? 0)

class PayloadCache {
  private readonly held = new Map<string, string | null>()
  private heldChars = 0

  get(source: string): string | null | undefined {
    return this.held.get(source)
  }

  hold(source: string, text: string | null): void {
    this.drop(source)
    this.held.set(source, text)
    this.heldChars += costOf(source, text)
    for (const oldest of this.held.keys()) {
      if (this.heldChars <= HELD_CHARS) return
      this.drop(oldest)
    }
  }

  private drop(source: string): void {
    const text = this.held.get(source)
    if (text === undefined) return
    this.held.delete(source)
    this.heldChars -= costOf(source, text)
  }
}

export const payloadCache = new PayloadCache()
