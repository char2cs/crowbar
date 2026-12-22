import { classifyHostFailure } from '@/features/hosts/lib/failure/classify-host-failure'
import { sayHello } from '@/features/hosts/lib/probe/host-hello'
import type { HostStatus } from '@/features/hosts/types/runtime/host-status'

const HOST_PROBE_TIMEOUT_MS = 5_000

type HostProbe = { status: Exclude<HostStatus, 'unknown' | 'probing'> }

export async function probeHost(hostId: string): Promise<HostProbe> {
  try {
    return { status: await sayHello(hostId, AbortSignal.timeout(HOST_PROBE_TIMEOUT_MS)) }
  } catch (err) {
    return { status: classifyHostFailure(err) }
  }
}
