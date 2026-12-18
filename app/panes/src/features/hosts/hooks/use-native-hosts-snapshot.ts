import { useEffect, useMemo, useState } from 'react'
import { hostStatusOf, subscribeHostStatusOf } from '@/features/hosts/lib/probe/host-status'
import { revokeHost } from '@/features/hosts/lib/pairing/host-revoke'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import type { Host } from '@/features/hosts/types/host'
import type { HostDotState } from '@/features/hosts/types/runtime/host-dot-state'
import { useConnectionStore } from '@/lib/ws/connection/connection-store'
import type { NativeHostsSettings } from '@/features/window/native-chrome/types/screen/native-hosts-settings'

function useHostStatusVersion(hostIds: readonly string[]): number {
  const [version, setVersion] = useState(0)
  const key = hostIds.join('\n')
  useEffect(() => {
    const bump = () => setVersion((v) => v + 1)
    const stops = key
      .split('\n')
      .filter(Boolean)
      .map((id) => subscribeHostStatusOf(id, bump))
    return () => stops.forEach((stop) => stop())
  }, [key])
  return version
}

function stateOf(id: string, hostStreams: Record<string, string | undefined>): HostDotState {
  const status = hostStatusOf(id)
  return status === 'up' && hostStreams[id] === 'disconnected' ? 'no-live-stream' : status
}

function hostEntry(host: Host, hostStreams: Record<string, string | undefined>) {
  return {
    id: host.id,
    name: host.name,
    endpoint: host.endpoint,
    state: stateOf(host.id, hostStreams),
  }
}

function buildSnapshot(
  hosts: readonly Host[],
  hostStreams: Record<string, string | undefined>,
  revoking: ReadonlySet<string>,
  shownHost: string | null,
): NativeHostsSettings {
  return {
    hosts: hosts.map((h) => hostEntry(h, hostStreams)),
    revoking: [...revoking],
    shownHost,
  }
}

function without(ids: ReadonlySet<string>, id: string): ReadonlySet<string> {
  const next = new Set(ids)
  next.delete(id)
  return next
}

export function useNativeHostsSnapshot(shownHost: string | null) {
  const hosts = useHostConfigStore((s) => s.hosts)
  const hostStreams = useConnectionStore((s) => s.hostStreams)
  const statusVersion = useHostStatusVersion(hosts.map((h) => h.id))
  const [revoking, setRevoking] = useState<ReadonlySet<string>>(() => new Set())

  const snapshot = useMemo(() => {
    void statusVersion
    return buildSnapshot(hosts, hostStreams, revoking, shownHost)
  }, [hosts, hostStreams, statusVersion, revoking, shownHost])

  const revoke = (id: string) => {
    const host = hosts.find((h) => h.id === id)
    if (!host || revoking.has(id)) return
    setRevoking((ids) => new Set(ids).add(id))
    void revokeHost(host).finally(() => setRevoking((ids) => without(ids, id)))
  }

  return { snapshot, revoke }
}
