const MAX_ENTRIES = 50

export class ScrollMemory {
  private readonly offsets = new Map<string, number>()

  remember(key: string, scrollTop: number): void {
    this.offsets.delete(key)
    this.offsets.set(key, scrollTop)
    if (this.offsets.size <= MAX_ENTRIES) return
    const oldest = this.offsets.keys().next().value
    if (oldest !== undefined) this.offsets.delete(oldest)
  }

  recall(key: string): number {
    return this.offsets.get(key) ?? 0
  }
}
