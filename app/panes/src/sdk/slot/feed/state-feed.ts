type Listener<T> = (value: T) => void

export class StateFeed<T> {
  private readonly listeners = new Set<Listener<T>>()
  private held: { value: T } | null = null

  current(): T | undefined {
    return this.held?.value
  }

  isFollowed(): boolean {
    return this.listeners.size > 0
  }

  set(value: T): void {
    this.held = { value }
    Array.from(this.listeners).forEach((listener) => listener(value))
  }

  subscribe(listener: Listener<T>): () => void {
    this.listeners.add(listener)
    if (this.held) listener(this.held.value)
    return () => void this.listeners.delete(listener)
  }
}
