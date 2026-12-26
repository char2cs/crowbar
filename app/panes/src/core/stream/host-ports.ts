import { createStore } from 'zustand'
import type { WsHostPorts } from '@/lib/ws/daemon/ws-host-ports'

const bound = createStore<{ ports: WsHostPorts | null }>()(() => ({ ports: null }))

export function bindHostPorts(ports: WsHostPorts): void {
  bound.setState({ ports })
}

export function hostPorts(): WsHostPorts {
  const { ports } = bound.getState()
  if (!ports) throw new Error('core is not bound: no host ports')
  return ports
}
