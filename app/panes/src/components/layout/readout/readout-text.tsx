import type { ReactNode } from 'react'
import { cn } from '@/lib/styling/class-names'
import type { NetState } from '../connection/net-state'
import type { ReadoutLines } from './face/readout-lines'
import { NET_INK, READOUT_SEGMENT, READOUT_SEPARATOR } from './face/readout-ink'

export function ReadoutText({
  lines,
  net,
  hosts,
}: {
  lines: ReadoutLines
  net: NetState
  hosts: ReactNode
}) {
  return (
    <>
      <span>
        <span className={READOUT_SEGMENT}>{lines.build}</span>
        {READOUT_SEPARATOR}
        <span data-net-state={net} className={cn(READOUT_SEGMENT, lines.netWarn && NET_INK[net])}>
          {lines.net}
        </span>
        {lines.reconnects && READOUT_SEPARATOR + lines.reconnects}
        {hosts}
      </span>
      <span>{lines.stats}</span>
    </>
  )
}
