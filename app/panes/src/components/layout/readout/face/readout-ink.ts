import type { HostNetState } from '@/components/layout/connection/host-net-state'

export const READOUT_INK = '#E0E0D0'

export const READOUT_SEPARATOR = '  '

export const READOUT_SEGMENT = 'whitespace-nowrap'

export const NET_INK: Record<HostNetState, string | undefined> = {
  ok: undefined,
  idle: undefined,
  reconnecting: 'text-warning',
  repair: 'text-warning',
  down: 'text-destructive',
}
