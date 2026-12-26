import type { Dispatch } from 'react'
import type { HostStatus } from '@/features/hosts/types/runtime/host-status'

export interface HostRuntimeState {
  status: HostStatus
  setStatus: Dispatch<HostStatus>
}
