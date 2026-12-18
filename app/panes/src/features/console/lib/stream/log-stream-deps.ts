import type { LogFrame } from '../record/log-frame'
import type { LogSocket } from './log-socket'
import type { LogStreamState } from './log-stream-state'
import type { Timers } from '../controller/timers'

export interface LogStreamDeps {
  open(path: string): LogSocket
  cursor(): number | null
  onFrame(frame: LogFrame): void
  onState(state: LogStreamState): void
  timers: Timers
}
