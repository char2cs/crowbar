import { holdScope, onSignal } from '@/core/stream/stream'
import type { ShellFrame } from '@/sdk/shell/shell-frame'

const EVENT_SIGNAL = 'extension.event'

interface Signalled {
  name: string
  payload: unknown
}

export class PageEvents {
  private readonly subscribed = new Map<number, string>()
  private release: (() => void) | null = null

  constructor(
    private readonly source: { hostId: string; spaceId: string; extensionId: string },
    private readonly post: (frame: ShellFrame) => void,
  ) {}

  subscribe(id: number, event: string): void {
    this.subscribed.set(id, event)
    this.release ??= this.listen()
  }

  unsubscribe(id: number): void {
    this.subscribed.delete(id)
    if (this.subscribed.size === 0) this.stop()
  }

  stop(): void {
    this.subscribed.clear()
    this.release?.()
    this.release = null
  }

  private listen(): () => void {
    const { hostId, spaceId } = this.source
    const scope = `space:${spaceId}`
    const release = holdScope(hostId, scope)
    const stop = onSignal<Signalled | undefined>(hostId, scope, EVENT_SIGNAL, (data, id) =>
      this.hear(data, id),
    )
    return () => {
      stop()
      release()
    }
  }

  private hear(data: Signalled | undefined, owner: string | undefined): void {
    const { extensionId, spaceId } = this.source
    if (!data || owner !== extensionId) return
    if (![...this.subscribed.values()].includes(data.name)) return
    const { name, payload } = data
    this.post({ kind: 'extension.event', extensionId, spaceId, name, payload })
  }
}
