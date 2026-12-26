import type { HostStatus } from '@/features/hosts/types/runtime/host-status'

export type HostDotState = HostStatus | 'no-live-stream' | 'not-available'
