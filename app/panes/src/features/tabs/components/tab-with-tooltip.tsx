import type { ComponentProps } from 'react'
import { WithTooltip } from '@/components/ui/tooltip'
import { isEditorContent } from '@/features/panes/types/pane-content'
import { useWorkspaceReadOnly } from '@/features/editor/hooks/use-workspace-read-only'
import { TabTooltipContent } from './tab-tooltip-content'
import { TabTrigger } from './tab-trigger'

type TabWithTooltipProps = Omit<ComponentProps<typeof TabTrigger>, 'readOnly'>

export function TabWithTooltip(props: TabWithTooltipProps) {
  const { buffer, displayName } = props
  const readOnly = useWorkspaceReadOnly(isEditorContent(buffer) ? buffer.workspaceId : null)
  return (
    <WithTooltip
      side="bottom"
      content={<TabTooltipContent buffer={buffer} displayName={displayName} readOnly={readOnly} />}
      trigger={<TabTrigger {...props} readOnly={readOnly} />}
    />
  )
}
