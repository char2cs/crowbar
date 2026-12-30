import { RowPicture } from '@/features/agent/composer/flow/row-picture'
import { useRowBadge } from '@/features/agent/composer/flow/use-row-badge'
import { ExtensionIcon } from '@/features/extension-page/extension-icon'
import type { SlotFlow } from '@/sdk/slot/slot-flow'

const ICON_BOX = 'size-4 shrink-0'

function BadgeIcon({ icon, picture }: { icon: string; picture?: string }) {
  const named = <ExtensionIcon icon={icon} className={ICON_BOX} />
  if (!picture) return named
  return <RowPicture path={picture} className={`${ICON_BOX} rounded-sm`} fallback={named} />
}

export function FlowBadge({ paneId, flow }: { paneId: string; flow: SlotFlow }) {
  const row = useRowBadge(paneId)
  const badge = flow.badge ?? row
  if (!badge) return null
  return (
    <span className="flex min-w-0 items-center gap-1.5 px-2 text-primary">
      <BadgeIcon {...badge} />
      <span className="truncate">{badge.label}</span>
    </span>
  )
}
