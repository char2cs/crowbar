import type { ReactNode } from 'react'
import { cn } from '@/lib/styling/class-names'
import { READOUT_INK } from './readout-ink'

export function ReadoutFace({ className, children }: { className?: string; children: ReactNode }) {
  return (
    <div
      aria-hidden="true"
      style={{ color: READOUT_INK }}
      className={cn(
        'pointer-events-none z-50 flex select-none flex-col whitespace-pre-wrap font-mono text-[length:calc(10px*var(--app-ui-scale))] leading-[calc(12px*var(--app-ui-scale))] tabular-nums [text-shadow:0_0_2px_#000,0_1px_1px_#000,1px_0_1px_#000]',
        className,
      )}
    >
      {children}
    </div>
  )
}
