import { askAsPage, type PageCaller } from './page-actions'
import { PageEvents } from './page-events'
import { fitTitle } from '@/sdk/layout/fit-title'
import { MAX_STATE_BYTES, SDK_MAJOR } from '@/sdk/sdk-limits'
import type { LifecycleMessage } from '@/sdk/pane/lifecycle-message'
import type { ShellFrame } from '@/sdk/shell/shell-frame'

export type PageShown = Pick<LifecycleMessage, 'paneId' | 'params' | 'state'>

export interface PageHandlers {
  shown(): PageShown
  registered(): void
  keepState(state: unknown): void
  keepTitle(title: string): void
  command(command: string): void
  followUp(then: unknown): void
}

export interface PageOwner extends PageCaller {
  hostId: string
  typeId: string
}

type Incoming = Readonly<Record<string, unknown>>
type Serve = (frame: Incoming) => string | undefined

const UNREADABLE = 'invalid message'

function parsed(data: unknown): Incoming | null {
  if (typeof data !== 'string') return null
  try {
    const frame = JSON.parse(data) as Incoming | null
    return frame?.sdk === SDK_MAJOR ? frame : null
  } catch {
    return null
  }
}

export class PageSession {
  private readonly events: PageEvents
  private isRegistered = false
  private stopped = false

  private readonly serves: Readonly<Record<string, Serve>> = {
    'pane.register': (frame) => this.register(frame),
    request: (frame) => this.request(frame),
    subscribe: (frame) => this.subscribe(frame),
    unsubscribe: (frame) => this.unsubscribe(frame),
    'pane.setState': (frame) => this.setState(frame),
    'pane.setTitle': (frame) => this.setTitle(frame),
    'command.run': (frame) => this.command(frame),
  }

  constructor(
    private readonly owner: PageOwner,
    private readonly post: (text: string) => void,
    private readonly handlers: PageHandlers,
  ) {
    this.events = new PageEvents(owner, (frame) => this.send(frame))
  }

  receive(data: unknown): void {
    if (this.stopped) return
    const refusal = this.serve(parsed(data))
    if (refusal) this.send({ kind: 'protocol.error', message: refusal })
  }

  send(frame: ShellFrame): void {
    if (!this.stopped) this.post(JSON.stringify({ sdk: SDK_MAJOR, ...frame }))
  }

  lifecycle(event: LifecycleMessage['event']): void {
    if (!this.isRegistered) return
    this.send({ kind: 'lifecycle', event, ...this.handlers.shown() })
  }

  stop(): void {
    this.stopped = true
    this.events.stop()
  }

  private serve(frame: Incoming | null): string | undefined {
    const kind = frame?.kind
    if (!frame || typeof kind !== 'string') return UNREADABLE
    if (!Object.hasOwn(this.serves, kind)) return `${kind} is not served here`
    return this.serves[kind](frame)
  }

  private register({ typeId }: Incoming): string | undefined {
    const { typeId: opened } = this.owner
    if (typeId !== opened) return `page registered as ${String(typeId)} but was opened as ${opened}`
    if (this.isRegistered) return 'page registered twice'
    this.isRegistered = true
    this.lifecycle('mount')
    this.handlers.registered()
    return undefined
  }

  private request({ id, method, params }: Incoming): string | undefined {
    if (typeof id !== 'number' || typeof method !== 'string') return UNREADABLE
    void askAsPage(this.owner, method, params).then((answer) => {
      if (this.stopped) return
      if ('error' in answer) return this.send({ kind: 'response', id, error: answer.error })
      this.send({ kind: 'response', id, result: answer.result })
      if (answer.then !== undefined) this.handlers.followUp(answer.then)
    })
    return undefined
  }

  private subscribe({ id, event }: Incoming): string | undefined {
    if (typeof id !== 'number' || typeof event !== 'string') return UNREADABLE
    this.events.subscribe(id, event)
    return undefined
  }

  private unsubscribe({ id }: Incoming): string | undefined {
    if (typeof id !== 'number') return UNREADABLE
    this.events.unsubscribe(id)
    return undefined
  }

  private setState({ state }: Incoming): string | undefined {
    const size = new TextEncoder().encode(JSON.stringify(state ?? null)).length
    if (size > MAX_STATE_BYTES) return `pane state is over ${MAX_STATE_BYTES} bytes`
    this.handlers.keepState(state)
    return undefined
  }

  private setTitle({ title }: Incoming): string | undefined {
    if (typeof title !== 'string') return UNREADABLE
    this.handlers.keepTitle(fitTitle(title))
    return undefined
  }

  private command({ command }: Incoming): string | undefined {
    if (typeof command !== 'string') return UNREADABLE
    this.handlers.command(command)
    return undefined
  }
}
