import type { ReadoutLines } from '@/components/layout/readout-lines'
import type { HostNetState } from '@/components/layout/host-net-state'
import type { NetState } from '@/components/layout/net-state'

export type NativeReadout = {
  lines: ReadoutLines
  net: NetState
  hosts: { name: string; net: HostNetState }[]
}
