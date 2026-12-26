import type { ReactNode } from 'react'
import { hostDotLabel, hostTone, type HostTone } from '@/features/hosts/lib/probe/host-tone'
import type { HostDotState } from '@/features/hosts/types/runtime/host-dot-state'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { cn } from '@/lib/styling/class-names'

const DOT_FILL: Record<HostTone, string> = {
  online: 'bg-success',
  offline: 'bg-destructive',
  'needs-attention': 'bg-warning-foreground dark:bg-warning',
  unsettled: 'border border-muted-foreground/65',
}

const CUT_AROUND_DOT =
  '[mask-image:radial-gradient(circle_at_calc(100%_-_1.5px)_calc(100%_-_1.5px),transparent_3.75px,black_4.25px)]'

export function HostStatusDot({
  hostId,
  state,
  labelled = false,
  showTitle = false,
  children,
}: {
  hostId: string
  state: HostDotState
  labelled?: boolean
  showTitle?: boolean
  children: ReactNode
}) {
  const tone = hostTone(state)
  const words = hostDotLabel(state)
  const dot = (
    <span
      data-testid={`host-status-${hostId}`}
      data-host-state={state}
      data-host-tone={tone}
      {...(labelled ? { role: 'img', 'aria-label': words } : { 'aria-hidden': true })}
      className={cn('absolute -right-px -bottom-px size-1.25 rounded-full', DOT_FILL[tone])}
    />
  )
  return (
    <span className="relative inline-flex shrink-0">
      <span className={cn('flex', CUT_AROUND_DOT)}>{children}</span>
      {labelled && showTitle ? <WithTooltip trigger={dot} content={words} /> : dot}
    </span>
  )
}
