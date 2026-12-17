class WebviewRegistry {
  private readonly created = new Map<string, Promise<unknown>>()

  register(id: string, promise: Promise<unknown>): void {
    this.created.set(id, promise)
  }

  unregister(id: string): Promise<unknown> | undefined {
    const promise = this.created.get(id)
    this.created.delete(id)
    return promise
  }

  get(id: string): Promise<unknown> | undefined {
    return this.created.get(id)
  }
}

export const webviewRegistry = new WebviewRegistry()
