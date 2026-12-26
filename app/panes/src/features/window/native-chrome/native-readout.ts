import type { ReadoutLines } from '@/components/layout/readout/face/readout-lines'
import type { HostNetState } from '@/components/layout/connection/host-net-state'
import type { NetState } from '@/components/layout/connection/net-state'

export type NativeReadout = {
  lines: ReadoutLines
  net: NetState
  hosts: { name: string; net: HostNetState }[]
}
