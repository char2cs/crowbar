export class InflightRequests<T> {
  private readonly pending = new Map<string, Promise<T>>()

  share(key: string, start: () => Promise<T>): Promise<T> {
    const running = this.pending.get(key)
    if (running) return running
    const request = start().finally(() => this.pending.delete(key))
    this.pending.set(key, request)
    return request
  }
}
