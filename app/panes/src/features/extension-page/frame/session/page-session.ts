import { modalServes } from './modal-handlers'
import { postAction } from './page-actions'
import type { PageHandlers } from './page-handlers'
import type { PageOwner } from './page-owner'
import { PageEvents } from './page-events'
import { fitTitle } from '@/sdk/layout/fit-title'
import { MAX_STATE_BYTES, SDK_MAJOR } from '@/sdk/sdk-limits'
import type { LifecycleMessage } from '@/sdk/pane/lifecycle-message'
import type { PaneParams } from '@/sdk/pane/pane-params'
import type { ShellFrame } from '@/sdk/shell/shell-frame'

type Incoming = Readonly<Record<string, unknown>>
type Serve = (frame: Incoming) => string | undefined

const UNREADABLE = 'invalid message'
const UNAVAILABLE = 'Unavailable'
const RESPONSE = 'response'

const DESKTOP_CALLS: Readonly<Record<string, string>> = {
  'shell.openFile': 'openFile',
  'shell.openRow': 'openRow',
  'shell.openThread': 'openThread',
  'shell.newThread': 'newThread',
  'shell.openSettings': 'openSettings',
  'shell.openExternal': 'openLink',
}

const isText = (value: unknown): value is string => typeof value === 'string'
const isCount = (value: unknown): value is number => typeof value === 'number'
const isParams = (value: unknown): value is PaneParams =>
  typeof value === 'object' && value !== null && Object.values(value).every(isText)

function parsed(data: unknown): Incoming | null {
  if (!isText(data)) return null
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

  private readonly serves: Readonly<Record<string, Serve>>
  private readonly pageServes: Readonly<Record<string, Serve>> = {
    'pane.register': (frame) => this.register(frame),
    request: (frame) => this.request(frame),
    subscribe: (frame) => this.subscribe(frame),
    unsubscribe: (frame) => this.unsubscribe(frame),
    'pane.setState': (frame) => this.setState(frame),
    'pane.setTitle': (frame) => this.setTitle(frame),
    'command.run': (frame) => this.command(frame),
    'pane.open': (frame) => this.open(frame),
  }

  constructor(
    private readonly owner: PageOwner,
    private readonly post: (text: string) => void,
    private readonly handlers: PageHandlers,
  ) {
    this.events = new PageEvents(owner, (frame) => this.send(frame))
    const ask = () => this.send({ kind: 'modal.dismissRequest' })
    const modal =
      handlers.modal && modalServes({ modal: handlers.modal, ask, unreadable: UNREADABLE })
    this.serves = { ...this.pageServes, ...modal }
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

  private refuseCall(call: string, id: number): undefined {
    const message = `${call} is not available on this device.`
    this.send({ kind: RESPONSE, id, error: { code: UNAVAILABLE, message } })
  }

  private serve(frame: Incoming | null): string | undefined {
    const kind = frame?.kind
    if (!frame || !isText(kind)) return UNREADABLE
    const { id } = frame
    const desktopOnly = Object.hasOwn(DESKTOP_CALLS, kind) && isCount(id)
    if (desktopOnly) return this.refuseCall(DESKTOP_CALLS[kind], id)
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
    if (!isCount(id) || !isText(method)) return UNREADABLE
    void postAction(this.owner, { action: method, origin: 'page', values: params }).then(
      (answer) => {
        if ('error' in answer) return this.send({ kind: RESPONSE, id, error: answer.error })
        this.send({ kind: RESPONSE, id, result: answer.result })
      },
    )
    return undefined
  }

  private subscribe({ id, event }: Incoming): string | undefined {
    if (!isCount(id) || !isText(event)) return UNREADABLE
    this.events.subscribe(id, event)
    return undefined
  }

  private unsubscribe({ id }: Incoming): string | undefined {
    if (!isCount(id)) return UNREADABLE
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
    if (!isText(title)) return UNREADABLE
    this.handlers.keepTitle(fitTitle(title))
    return undefined
  }

  private command({ command }: Incoming): string | undefined {
    if (!isText(command)) return UNREADABLE
    this.handlers.command(command)
    return undefined
  }

  private open({ typeId, params }: Incoming): string | undefined {
    if (!isText(typeId) || !isParams(params)) return UNREADABLE
    if (this.handlers.open(typeId, params)) return undefined
    return `${typeId} is not a tab this page can open`
  }
}
