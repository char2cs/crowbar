import { CloudIcon, DesktopIcon } from '@phosphor-icons/react'
import { HostStatusDot } from '@/features/hosts/components/status/host-status-dot'
import { HOST_PLACE_LOCAL, hostPlace } from '@/features/hosts/lib/placement/host-place'
import type { HostDotState } from '@/features/hosts/types/runtime/host-dot-state'
import { cn } from '@/lib/styling/class-names'

export function HostStatusIcon({
  hostId,
  state,
  weight = 'regular',
  showTitle = true,
  className,
}: {
  hostId: string
  state: HostDotState
  weight?: 'regular' | 'bold'
  showTitle?: boolean
  className?: string
}) {
  const place = hostPlace(hostId)
  const Icon = place === HOST_PLACE_LOCAL ? DesktopIcon : CloudIcon
  return (
    <HostStatusDot hostId={hostId} state={state} labelled showTitle={showTitle}>
      <Icon
        aria-hidden="true"
        data-host-place={place}
        weight={weight}
        className={cn('size-4', className)}
      />
    </HostStatusDot>
  )
}
