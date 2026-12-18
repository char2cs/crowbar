import { cn } from '@/lib/styling/class-names'
import { formatHostEntry } from '../readout/build-readout-lines'
import type { HostNetState } from './host-net-state'
import { NET_INK, READOUT_SEGMENT } from '../readout/face/readout-ink'

export function HostEntryText({ name, net }: { name: string; net: HostNetState }) {
  return (
    <span data-host-net={net} className={cn(READOUT_SEGMENT, NET_INK[net])}>
      {formatHostEntry(name, net)}
    </span>
  )
}
