import type { LogFrame } from '../record/log-frame'
import type { LogSocket } from '../stream/log-socket'
import type { LogStreamState } from '../stream/log-stream-state'
import type { Timers } from '../stream/timers'

interface ConsoleView {
  open: boolean
  cursor: number | null
  setStream(state: LogStreamState): void
  ingest(frames: readonly LogFrame[]): void
}

interface Unsubscribe {
  (): void
}

interface StoreListener {
  (state: ConsoleView, previous: ConsoleView): void
}

interface ConsoleStore {
  getState(): ConsoleView
  subscribe(listener: StoreListener): Unsubscribe
}

export interface ControllerDeps {
  store: ConsoleStore
  open(path: string): LogSocket
  timers: Timers
}
