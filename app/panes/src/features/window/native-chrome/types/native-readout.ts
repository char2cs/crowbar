import type { HostNetState, NetState, ReadoutLines } from '@/components/layout/build-readout-lines'

export type NativeReadout = {
  lines: ReadoutLines
  net: NetState
  hosts: { name: string; net: HostNetState }[]
}
