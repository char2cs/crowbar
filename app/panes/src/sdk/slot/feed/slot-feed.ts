type Listener<T> = (value: T) => void

export class SlotFeed<T> {
  private readonly listeners = new Set<Listener<T>>()

  private value: T

  constructor(private readonly empty: T) {
    this.value = empty
  }

  current(): T {
    return this.value
  }

  set(value: T): void {
    this.value = value
    this.listeners.forEach((listener) => listener(value))
  }

  forget(): void {
    this.set(this.empty)
  }

  subscribe(listener: Listener<T>): () => void {
    this.listeners.add(listener)
    return () => void this.listeners.delete(listener)
  }
}
