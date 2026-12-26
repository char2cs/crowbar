import type { HostDotState } from '@/features/hosts/types/runtime/host-dot-state'
import type { BuildInfo } from '@/lib/build/build-info'
import type { FrameStats } from '@/lib/perf/frame-stats'
import type { NetState } from '@/components/layout/connection/net-state'
import type { HostNetState } from '@/components/layout/connection/host-net-state'
import type { ReadoutSnapshot } from './readout-snapshot'
import type { ReadoutLines } from './readout-lines'
import type { ConnectionHealth } from '@/components/layout/connection/connection-health'

const NET = {
  ok: 'ok',
  reconnecting: 'reconnecting',
  down: 'down',
  idle: 'idle',
  repair: 'repair',
} as const

export function netStateOf({ status, degraded }: ConnectionHealth): NetState {
  if (status === NET.idle) return NET.idle
  if (status === 'disconnected') return NET.down
  return degraded ? NET.reconnecting : NET.ok
}

const NET_LABEL: Record<HostNetState, string> = {
  [NET.ok]: 'ok',
  [NET.reconnecting]: NET.reconnecting,
  [NET.down]: 'DOWN',
  [NET.repair]: NET.repair,
  [NET.idle]: '--',
}

const HOST_NET: Record<HostDotState, HostNetState> = {
  up: NET.ok,
  'no-live-stream': NET.reconnecting,
  down: NET.down,
  'not-available': NET.down,
  'needs-repair': NET.repair,
  'update-required': NET.repair,
  unknown: NET.idle,
  probing: NET.idle,
}

export function hostNetStateOf(state: HostDotState): HostNetState {
  return HOST_NET[state]
}

const HOST_NAME_MAX = 14

export function formatHostEntry(name: string, net: HostNetState): string {
  const short = name.length > HOST_NAME_MAX ? `${name.slice(0, HOST_NAME_MAX - 1)}…` : name
  return `${short} ${NET_LABEL[net]}`
}

function formatTimestamp(iso?: string): string {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function formatBuild(info: BuildInfo): string {
  return [
    info.channel === 'release' ? '' : info.channel,
    info.version ?? formatTimestamp(info.timestamp),
  ]
    .filter(Boolean)
    .join(' ')
}

function formatFrame({ fps, maxDt, drops }: FrameStats): string {
  const max = maxDt > 0 ? `${maxDt}ms` : '--ms'
  return `${fps > 0 ? fps : '--'}fps ${max}${drops > 0 ? `/${drops}` : ''}`
}

export function formatReadout(s: ReadoutSnapshot): ReadoutLines {
  const frame = formatFrame(s.frame)
  const { pty, ag, ws } = s.counts
  return {
    build: formatBuild(s.info),
    net: `net ${NET_LABEL[s.net]}`,
    reconnects: s.reconnects > 0 ? `rc${s.reconnects}` : '',
    stats: s.net === NET.down ? frame : `${frame}  pty${pty} ag${ag} ws${ws}`,
    netWarn: s.net === NET.reconnecting || s.net === NET.down,
  }
}
