import { classifyHostFailure } from '@/features/hosts/lib/classify-host-failure'
import { sayHello } from '@/features/hosts/lib/probe/host-hello'
import type { HostStatus } from '@/features/hosts/types/runtime/host-status'

type HostProbe = { status: Exclude<HostStatus, 'unknown' | 'probing'> }

export async function probeHost(hostId: string): Promise<HostProbe> {
  try {
    return { status: await sayHello(hostId) }
  } catch (err) {
    return { status: classifyHostFailure(err) }
  }
}
