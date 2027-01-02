import { reportBackground } from '@/lib/errors/report'
import { wsManager } from '@/core/stream/ws-manager'
import { qualify } from '@/lib/host/host-path'
import { decodeFrame, unknownPart } from '@/core/frames'
import { type Frame } from '@/core/frame'
import { FrameError } from '@/core/frame-error'
import type { Problem } from '@/lib/errors/problem/problem'
import type { ScopeKindHandler } from '@/core/stream/scope/scope-kind-handler'
import type { ScopeWatch } from '@/core/stream/scope/scope-watch'
import { UserFacingError } from '@/lib/errors/user-facing-error'

type SignalFrame = Extract<Frame, { t: 'signal' }>

const SPACES = 'spaces'
const OPERATIONS = 'operations'
const HOST_SCOPES = [SPACES, OPERATIONS]
const SPACE = 'space'
const LIST_KINDS = [SPACES, SPACE]
const STALLED_AFTER = 2
const SUB = 'sub'
const UNSUB = 'unsub'

function kindOf(scope: string): string {
  const colon = scope.indexOf(':')
  return colon < 0 ? scope : scope.slice(0, colon)
}

function keyOf(scope: string): string {
  const colon = scope.indexOf(':')
  return colon < 0 ? '' : scope.slice(colon + 1)
}

function listen<T>(registry: Map<string, Set<T>>, scope: string, listener: T): () => void {
  const set = registry.get(scope) ?? new Set<T>()
  registry.set(scope, set.add(listener))
  return () => {
    set.delete(listener)
    if (set.size === 0 && registry.get(scope) === set) registry.delete(scope)
  }
}

export class HostStream {
  private readonly endpoint: string
  private readonly holds = new Map<string, number>()
  private readonly watches = new Map<string, Set<ScopeWatch>>()
  private readonly signals = new Map<string, Set<(f: SignalFrame) => void>>()
  private readonly current = new Set<string>()
  private readonly awaiting = new Set<string>()
  private readonly failures = new Map<string, number>()
  private readonly failureListeners = new Set<() => void>()
  private ready = false
  private stopSocket: (() => void) | null = null
  epoch: string | undefined

  constructor(
    readonly hostId: string,
    private readonly handlers: () => Readonly<Record<string, ScopeKindHandler>>,
  ) {
    this.endpoint = qualify(hostId, '/v1/stream')
  }

  start(): void {
    if (this.stopSocket) return
    const stopDrops = wsManager.onDrop(this.endpoint, () => {
      const unanswered = [...this.holds.keys()].filter((scope) => !this.current.has(scope))
      this.ready = false
      this.current.clear()
      for (const scope of unanswered) this.snapshotFailed(scope)
    })
    const stop = wsManager.subscribe(this.endpoint, (raw) => this.onMessage(raw))
    const letGo = HOST_SCOPES.map((scope) => this.hold(scope))
    this.stopSocket = () => {
      for (const release of letGo) release()
      this.ready = false
      stopDrops()
      stop()
    }
  }

  stop(): void {
    this.stopSocket?.()
    this.stopSocket = null
  }

  opened(): Promise<void> {
    return wsManager.opened(this.endpoint)
  }

  private handler(scope: string): ScopeKindHandler | undefined {
    return this.handlers()[kindOf(scope)]
  }

  private send(req: { op: string; scope: string; since?: number; bytes?: number }): void {
    wsManager.send(this.endpoint, req)
  }

  private sub(scope: string): void {
    this.current.delete(scope)
    this.awaiting.add(scope)
    const h = this.handler(scope)
    h?.subscribed?.(this.hostId, scope)
    const since = h?.since?.(this.hostId, keyOf(scope))
    const bytes = h?.bytes?.(this.hostId, keyOf(scope))
    this.send({ op: SUB, scope, ...(since && { since }), ...(bytes && { bytes }) })
  }

  hold(scope: string): () => void {
    const count = this.holds.get(scope) ?? 0
    this.holds.set(scope, count + 1)
    if (count === 0 && this.ready) this.sub(scope)
    let released = false
    return () => {
      if (released) return
      released = true
      this.release(scope)
    }
  }

  private release(scope: string): void {
    const left = (this.holds.get(scope) ?? 0) - 1
    if (left > 0) {
      this.holds.set(scope, left)
      return
    }
    if (!this.holds.delete(scope)) return
    this.current.delete(scope)
    this.awaiting.delete(scope)
    this.failures.delete(scope)
    if (this.ready) this.send({ op: UNSUB, scope })
  }

  resubscribe(scope: string): void {
    if (!this.holds.has(scope) || !this.ready) return
    this.current.delete(scope)
    this.send({ op: UNSUB, scope })
    this.sub(scope)
  }

  holding(scope: string): boolean {
    return this.holds.has(scope)
  }

  watch(scope: string, watch: ScopeWatch): () => void {
    const stop = listen(this.watches, scope, watch)
    if (this.current.has(scope)) watch.synced?.()
    return stop
  }

  onSignal(scope: string, kind: string, cb: (data: unknown, id?: string) => void): () => void {
    return listen(this.signals, scope, (f: SignalFrame) => {
      if (f.kind === kind) cb(f.data, f.id)
    })
  }

  isListStalled(): boolean {
    return [...this.failures].some(
      ([scope, times]) => LIST_KINDS.includes(kindOf(scope)) && times >= STALLED_AFTER,
    )
  }

  onFailure(listener: () => void): () => void {
    this.failureListeners.add(listener)
    return () => void this.failureListeners.delete(listener)
  }

  private snapshotFailed(scope: string): void {
    this.awaiting.delete(scope)
    const times = (this.failures.get(scope) ?? 0) + 1
    this.failures.set(scope, times)
    for (const w of [...(this.watches.get(scope) ?? [])]) w.failed?.(times)
    for (const listener of [...this.failureListeners]) listener()
  }

  private dropScope(scope: string, why: unknown, problem?: Problem): void {
    const told = [...(this.watches.get(scope) ?? [])].filter((w) => w.refused)
    if (told.length === 0) reportBackground(why, { action: `Stream ${scope}` })
    this.current.delete(scope)
    if (this.holds.delete(scope) && this.ready) this.send({ op: UNSUB, scope })
    for (const w of told) w.refused?.(problem)
  }

  private onReady(next: string): void {
    this.ready = true
    if (next !== this.epoch) {
      this.epoch = next
      for (const h of Object.values(this.handlers())) h.epoch?.(this.hostId, next)
    }
    for (const scope of this.holds.keys()) this.sub(scope)
  }

  private onSynced(scope: string): void {
    this.current.add(scope)
    this.awaiting.delete(scope)
    this.failures.delete(scope)
    for (const w of [...(this.watches.get(scope) ?? [])]) w.synced?.()
  }

  private onClosed(f: Extract<Frame, { t: 'closed' }>): void {
    if (f.reason === 'resync') return this.sub(f.scope)
    const why = new UserFacingError(f.problem?.message ?? `${f.scope} was ${f.reason}`)
    this.dropScope(f.scope, why, f.problem)
  }

  private onFrame(f: Frame): void {
    if (f.t === 'ready') return this.onReady(f.epoch)
    if (f.t === 'error') {
      return reportBackground(new UserFacingError(f.problem.message), { action: 'Stream' })
    }
    if (!this.holds.has(f.scope)) return
    this.reportUnknown(f.scope, unknownPart(f))
    this.handler(f.scope)?.frame(this.hostId, f)
    if (f.t === 'signal') for (const cb of [...(this.signals.get(f.scope) ?? [])]) cb(f)
    if (f.t === 'synced') this.onSynced(f.scope)
    if (f.t === 'closed') this.onClosed(f)
  }

  private reportUnknown(scope: string, what: string | undefined): void {
    if (!what) return
    reportBackground(new UserFacingError(`stream: unknown ${what}`), { action: `Stream ${scope}` })
  }

  private askAgain(scope: string, err: unknown): void {
    reportBackground(err, { action: `Stream ${scope}` })
    if (this.awaiting.has(scope)) this.snapshotFailed(scope)
    if ((this.failures.get(scope) ?? 0) < STALLED_AFTER) this.resubscribe(scope)
  }

  private onBadFrame(err: unknown): void {
    const scope = err instanceof FrameError ? err.scope : undefined
    if (!scope) return reportBackground(err, { action: 'Stream' })
    if (!this.holds.has(scope)) return
    if (HOST_SCOPES.includes(scope)) return this.askAgain(scope, err)
    this.dropScope(scope, err)
  }

  private onMessage(raw: unknown): void {
    if ((raw as { reconnected?: unknown } | null)?.reconnected === true) return
    let f: Frame
    try {
      f = decodeFrame(raw)
    } catch (err) {
      return this.onBadFrame(err)
    }
    this.onFrame(f)
  }
}
