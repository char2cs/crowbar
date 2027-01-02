import { create } from 'zustand'
import type { ApiError } from '@/lib/errors/problem/api-error'
import type { Problem } from '@/lib/errors/problem/problem'
import { LOCAL_HOST_ID } from '../daemon/local-host-id'
import { STATUS, type ConnectionStatus } from './connection-status'
import type { Migrating } from './migrating'
import { haltDaemon } from '../daemon/daemon-halt'

interface ConnectionState {
  status: ConnectionStatus
  migrating: Migrating | null
  degraded: boolean
  reconnects: number
  hostStreams: Record<string, ConnectionStatus>
  failures: Record<string, ApiError>
  channels: Record<string, ChannelState>
}

interface ChannelState {
  hostId: string
  open: boolean
}

function deriveStatus(channels: Record<string, ChannelState>, hostId: string): ConnectionStatus {
  let seen = false
  for (const channel of Object.values(channels)) {
    if (channel.hostId !== hostId) continue
    if (channel.open) return STATUS.connected
    seen = true
  }
  return seen ? STATUS.disconnected : STATUS.idle
}

function deriveDegraded(channels: Record<string, ChannelState>, status: ConnectionStatus): boolean {
  if (status !== STATUS.connected) return false
  for (const channel of Object.values(channels)) {
    if (channel.hostId === LOCAL_HOST_ID && !channel.open) return true
  }
  return false
}

export const useConnectionStore = create<ConnectionState>(() => ({
  status: STATUS.idle,
  migrating: null,
  degraded: false,
  reconnects: 0,
  hostStreams: {},
  failures: {},
  channels: {},
}))

export function isLinkDown(hostId: string): boolean {
  const { status, hostStreams } = useConnectionStore.getState()
  const link = hostId === LOCAL_HOST_ID ? status : hostStreams[hostId]
  return link === STATUS.disconnected || link === STATUS.migrating
}

function publish(migrating: Migrating | null): void {
  const prev = useConnectionStore.getState()
  const { channels } = prev
  const local = deriveStatus(channels, LOCAL_HOST_ID)
  const nextMigrating = local === STATUS.connected ? null : migrating
  const status: ConnectionStatus = nextMigrating ? STATUS.migrating : local
  const degraded = deriveDegraded(channels, status)
  const hostStreams: Record<string, ConnectionStatus> = {}
  for (const { hostId } of Object.values(channels)) {
    if (hostId !== LOCAL_HOST_ID) hostStreams[hostId] = deriveStatus(channels, hostId)
  }
  const sameHosts =
    Object.keys(hostStreams).length === Object.keys(prev.hostStreams).length &&
    Object.entries(hostStreams).every(([hostId, next]) => prev.hostStreams[hostId] === next)
  if (
    prev.status === status &&
    prev.migrating === nextMigrating &&
    prev.degraded === degraded &&
    sameHosts
  ) {
    return
  }
  const recovered = prev.status === STATUS.disconnected && status === STATUS.connected
  useConnectionStore.setState({
    status,
    migrating: nextMigrating,
    degraded,
    reconnects: recovered ? prev.reconnects + 1 : prev.reconnects,
    hostStreams,
  })
}

function setFailure(endpoint: string, failure: ApiError | undefined): void {
  const { failures } = useConnectionStore.getState()
  if (failures[endpoint] === failure) return
  const next = { ...failures }
  delete next[endpoint]
  useConnectionStore.setState({ failures: failure ? { ...next, [endpoint]: failure } : next })
}

function reportChannel(endpoint: string, channel: ChannelState): void {
  const { channels } = useConnectionStore.getState()
  useConnectionStore.setState({ channels: { ...channels, [endpoint]: channel } })
  publish(useConnectionStore.getState().migrating)
}

export function reportChannelOpened(endpoint: string, hostId: string): void {
  setFailure(endpoint, undefined)
  reportChannel(endpoint, { hostId, open: true })
}

export function reportChannelClosed(endpoint: string, hostId: string): void {
  reportChannel(endpoint, { hostId, open: false })
}

export function reportChannelFailure(endpoint: string, failure: ApiError): void {
  setFailure(endpoint, failure)
}

export function reportChannelGone(endpoint: string): void {
  setFailure(endpoint, undefined)
  const channels = { ...useConnectionStore.getState().channels }
  delete channels[endpoint]
  useConnectionStore.setState({ channels })
  publish(useConnectionStore.getState().migrating)
}

export function reportMigrating(migrating: Migrating): void {
  publish(migrating)
}

export function reportDaemonRefusal(problem: Problem): boolean {
  if (problem.code === 'daemon_halted') {
    haltDaemon(problem.message)
    return true
  }
  if (problem.code !== 'daemon_migrating') return false
  reportMigrating({ message: problem.message })
  return true
}
