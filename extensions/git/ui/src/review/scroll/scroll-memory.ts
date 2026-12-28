import type { ScrollPlace } from './scroll-place'

const MAX_ENTRIES = 50

export class ScrollMemory {
  private readonly places = new Map<string, ScrollPlace>()

  remember(key: string, place: ScrollPlace): void {
    this.places.delete(key)
    this.places.set(key, place)
    if (this.places.size <= MAX_ENTRIES) return
    const oldest = this.places.keys().next().value
    if (oldest !== undefined) this.places.delete(oldest)
  }

  recall(key: string): ScrollPlace | undefined {
    return this.places.get(key)
  }
}
