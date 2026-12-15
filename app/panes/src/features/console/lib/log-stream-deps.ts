import type { LogFrame } from './frames'
import type { LogSocket } from './log-socket'
import type { LogStreamState } from './log-stream-state'

export interface LogStreamDeps {
  open: (path: string) => LogSocket
  cursor: () => number | null
  onFrame: (frame: LogFrame) => void
  onState: (state: LogStreamState) => void
  timers: {
    set: (fn: () => void, ms: number) => unknown
    clear: (handle: unknown) => void
  }
}
