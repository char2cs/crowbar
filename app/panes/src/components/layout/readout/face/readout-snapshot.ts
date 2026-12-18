import type { BuildInfo } from '@/lib/build/build-info'
import type { FrameStats } from '@/lib/perf/frame-stats'
import type { NetState } from '@/components/layout/connection/net-state'

export interface ReadoutSnapshot {
  info: BuildInfo
  net: NetState
  reconnects: number
  frame: FrameStats
  counts: { pty: number; ag: number; ws: number }
}
