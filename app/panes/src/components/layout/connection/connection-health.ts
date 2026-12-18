import type { ConnectionStatus } from '@/lib/ws/connection-status'

export interface ConnectionHealth {
  status: ConnectionStatus
  degraded: boolean
}
