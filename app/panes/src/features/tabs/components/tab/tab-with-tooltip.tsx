import type { ComponentProps } from 'react'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'
import { useReadOnlyReason } from '@/features/editor/hooks/appearance/use-read-only-reason'
import { TabTooltipContent } from './tab-tooltip-content'
import { TabTrigger } from './tab-trigger'

type TabWithTooltipProps = Omit<ComponentProps<typeof TabTrigger>, 'readOnly'>

export function TabWithTooltip(props: TabWithTooltipProps) {
  const { buffer, displayName } = props
  const readOnly = useReadOnlyReason() !== null
  return (
    <WithTooltip
      side="bottom"
      content={<TabTooltipContent buffer={buffer} displayName={displayName} readOnly={readOnly} />}
      trigger={<TabTrigger {...props} readOnly={readOnly} />}
    />
  )
}
