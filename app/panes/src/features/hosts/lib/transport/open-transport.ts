import { createTransport } from '@/lib/ws/socket/create-transport'
import { hostPorts } from '@/features/hosts/lib/transport/ws-host-ports'

export function openTransport(endpoint: string) {
  return createTransport(endpoint, hostPorts.isLocalHost)
}
