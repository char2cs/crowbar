import { useRowBadge } from '@/features/agent/composer/flow/use-row-badge'
import { ExtensionIcon } from '@/features/extension-page/extension-icon'
import type { SlotFlow } from '@/sdk/slot/slot-flow'

export function FlowBadge({ paneId, flow }: { paneId: string; flow: SlotFlow }) {
  const row = useRowBadge(paneId)
  const badge = flow.badge ?? row
  if (!badge) return null
  return (
    <span className="flex min-w-0 items-center gap-1.5 px-2 text-primary">
      <ExtensionIcon icon={badge.icon} className="size-4 shrink-0" />
      <span className="truncate">{badge.label}</span>
    </span>
  )
}
