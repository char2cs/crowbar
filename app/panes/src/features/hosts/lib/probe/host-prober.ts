import { hostsRegistered } from '@/features/hosts/lib/pairing/host-registration'
import { probeHost } from '@/features/hosts/lib/probe/host-probe'
import type { ProbeScope } from '@/features/hosts/lib/probe/probe-scope'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import {
  destroyHostRuntime,
  getHostRuntime,
  getOrCreateHostRuntime,
  subscribeHostStatus,
} from '@/features/hosts/stores/host-runtime-registry'
import type { HostStatus } from '@/features/hosts/types/runtime/host-status'
const HOST_PROBE_INTERVAL_MS = 15_000

const DOWN_FIRST_RETRY_MS = 1_000

const DOWN: HostStatus = 'down'

const EVERY_HOST: ProbeScope = { wants: () => true, follow: () => () => {} }

const statusOf = (hostId: string) => getHostRuntime(hostId)?.getState().status

export function startHostProber(scope: ProbeScope = EVERY_HOST): () => void {
  const probes = new HostProbes(scope)
  probes.follow()
  const stopFollowing = [useHostConfigStore.subscribe(probes.follow), scope.follow(probes.follow)]
  return () => {
    for (const stop of stopFollowing) stop()
    probes.stop()
  }
}

class HostProbes {
  private readonly loops = new Map<string, ProbeLoop>()
  private readonly probed = new Set<string>()

  constructor(private readonly scope: ProbeScope) {}

  readonly follow = () => {
    const configured = new Set(useHostConfigStore.getState().hosts.map((host) => host.id))
    for (const hostId of this.probed) if (!configured.has(hostId)) this.forget(hostId)
    for (const hostId of configured) this.match(hostId)
  }

  stop() {
    for (const hostId of this.loops.keys()) this.drop(hostId)
  }

  private match(hostId: string) {
    if (!this.scope.wants(hostId)) return this.drop(hostId)
    if (this.loops.has(hostId)) return
    this.probed.add(hostId)
    this.loops.set(hostId, new ProbeLoop(hostId))
  }

  private drop(hostId: string) {
    this.loops.get(hostId)?.stop()
    this.loops.delete(hostId)
  }

  private forget(hostId: string) {
    this.drop(hostId)
    this.probed.delete(hostId)
    destroyHostRuntime(hostId)
  }
}

class ProbeLoop {
  private stopped = false
  private registered = false
  private probing = false
  private timer: ReturnType<typeof setTimeout> | undefined
  private downRetry = DOWN_FIRST_RETRY_MS
  private last: HostStatus | undefined
  private readonly stopWatching: () => void

  constructor(private readonly hostId: string) {
    this.last = statusOf(hostId)
    this.stopWatching = subscribeHostStatus(hostId, () => this.noticeStatus())
    void hostsRegistered().then(() => this.begin())
  }

  stop() {
    this.stopped = true
    this.stopWatching()
    clearTimeout(this.timer)
  }

  private begin() {
    if (this.stopped) return
    this.registered = true
    void this.tick()
  }

  private next(delay: number) {
    clearTimeout(this.timer)
    this.timer = setTimeout(() => void this.tick(), delay)
  }

  private retryDown() {
    this.next(this.downRetry)
    this.downRetry = Math.min(this.downRetry * 2, HOST_PROBE_INTERVAL_MS)
  }

  private async tick() {
    this.probing = true
    const runtime = getOrCreateHostRuntime(this.hostId).getState()
    if (runtime.status === 'unknown') runtime.setStatus('probing')
    const probe = await probeHost(this.hostId)
    if (this.stopped) return
    getOrCreateHostRuntime(this.hostId).getState().setStatus(probe.status)
    if (this.stopped) return
    this.probing = false
    if (probe.status === DOWN) return this.retryDown()
    this.downRetry = DOWN_FIRST_RETRY_MS
    this.next(HOST_PROBE_INTERVAL_MS)
  }

  private noticeStatus() {
    const status = statusOf(this.hostId)
    const wentDown = status === DOWN && this.last !== DOWN
    this.last = status
    const idle = this.registered && !this.probing && !this.stopped
    if (wentDown && idle) this.retryDown()
  }
}
