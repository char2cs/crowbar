import type { ConsoleController } from './console-controller'
import type { ControllerDeps } from './controller-deps'
import { LOG_STATE, type LogStreamState } from '../stream/log-stream-state'
import type { LogFrame } from '../record/log-frame'
import { createLogStream, type LogStream } from '../stream/log-stream'

const FLUSH_MS = 50

class StreamController implements ConsoleController {
  private queue: LogFrame[] = []
  private replay: LogFrame[] | null = null
  private flushTimer: unknown = null
  private readonly stream: LogStream
  private readonly unsubscribe: () => void

  constructor(private readonly deps: ControllerDeps) {
    this.stream = createLogStream({
      open: deps.open,
      cursor: () => deps.store.getState().cursor,
      onFrame: (frame) => this.onFrame(frame),
      onState: (state) => this.onState(state),
      timers: deps.timers,
    })
    this.unsubscribe = deps.store.subscribe((state, previous) => {
      if (state.open !== previous.open) this.reconcile()
    })
    this.reconcile()
  }

  dispose(): void {
    this.unsubscribe()
    this.flush()
    this.stream.stop()
  }

  private flush(): void {
    if (this.flushTimer !== null) this.deps.timers.clear(this.flushTimer)
    this.flushTimer = null
    if (this.queue.length === 0) return
    const frames = this.queue
    this.queue = []
    this.deps.store.getState().ingest(frames)
  }

  private onFrame(frame: LogFrame): void {
    this.accept(frame)
    if (this.queue.length > 0)
      this.flushTimer ??= this.deps.timers.set(() => this.flush(), FLUSH_MS)
  }

  private accept(frame: LogFrame): void {
    if (this.replay === null) return void this.queue.push(frame)
    this.replay.push(frame)
    if (frame.type === 'ready') this.endReplay(this.replay)
  }

  private endReplay(replayed: LogFrame[]): void {
    this.queue.push(...replayed)
    this.replay = null
  }

  private onState(state: LogStreamState): void {
    if (state === LOG_STATE.connecting || state === LOG_STATE.reconnecting) this.replay = []
    if (state === LOG_STATE.idle) this.replay = null
    this.deps.store.getState().setStream(state)
  }

  private reconcile(): void {
    const wanted = this.deps.store.getState().open
    if (wanted && !this.stream.running()) this.stream.start()
    if (wanted || !this.stream.running()) return
    this.flush()
    this.stream.stop()
  }
}

export function createConsoleController(deps: ControllerDeps): ConsoleController {
  return new StreamController(deps)
}
