export class TerminalFocusRegistry {
  private readonly handlers = new Map<string, () => void>()
  private order: string[] = []

  register(id: string, focus: () => void) {
    this.handlers.set(id, focus)
    this.order = [...this.order.filter((existing) => existing !== id), id]
  }

  clear(id: string) {
    this.handlers.delete(id)
    this.order = this.order.filter((existing) => existing !== id)
  }

  requestFocus() {
    const lastId = this.order.at(-1)
    if (lastId) this.handlers.get(lastId)?.()
  }
}
