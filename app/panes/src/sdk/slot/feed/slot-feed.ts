type Listener<T> = (value: T) => void

export class SlotFeed<T> {
  private readonly listeners = new Set<Listener<T>>()

  constructor(private value: T) {}

  current(): T {
    return this.value
  }

  set(value: T): void {
    this.value = value
    this.listeners.forEach((listener) => listener(value))
  }

  subscribe(listener: Listener<T>): () => void {
    this.listeners.add(listener)
    return () => void this.listeners.delete(listener)
  }
}
