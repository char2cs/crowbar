import { LockIcon } from '@phosphor-icons/react'
import type { ComponentProps } from 'react'
import { Tab } from '@/components/ui/tabs/tabs'
import { cn } from '@/lib/styling/class-names'
import { isEditorContent, type PaneContent } from '@/features/panes/types/content/pane-content'
import { TabTitle } from './tab-title'
import { tabAriaLabel } from './tab-aria-label'
import { TabBufferIcon } from './tab-buffer-icon'

const DIRTY_ACTIVE_STYLE =
  'rounded-sm border-primary shadow-xs shadow-black/10 ' +
  'not-disabled:inset-shadow-[0_1px_var(--elevated-highlight)] ' +
  'active:inset-shadow-[0_1px_--theme(--color-black/8%)] active:shadow-none'

const READ_ONLY_SUFFIX = ' (read-only)'

type TabHandlers = Pick<
  ComponentProps<typeof Tab>,
  'onClick' | 'onMouseDown' | 'onDoubleClick' | 'onContextMenu' | 'onKeyDown' | 'onAuxClick'
>

interface TabTriggerProps extends TabHandlers {
  buffer: PaneContent
  displayName: string
  isActive: boolean
  isDraggedTab: boolean
  readOnly: boolean
}

export function TabTrigger({
  buffer,
  displayName,
  isActive,
  isDraggedTab,
  readOnly,
  ...handlers
}: TabTriggerProps) {
  const isDirtyEditor = isEditorContent(buffer) && buffer.isDirty
  return (
    <Tab
      role="tab"
      aria-selected={isActive}
      aria-label={`${tabAriaLabel(buffer)}${readOnly ? READ_ONLY_SUFFIX : ''}`}
      tabIndex={isActive ? 0 : -1}
      isActive={isActive}
      isDragged={isDraggedTab}
      variant="ghost"
      className={cn(
        'h-8 max-w-full',
        'gap-1.5 pl-2.5 pr-8',
        isActive && isDirtyEditor && DIRTY_ACTIVE_STYLE,
      )}
      {...handlers}
    >
      <div className="grid size-3.5 shrink-0 place-content-center">
        <TabBufferIcon buffer={buffer} />
      </div>
      <TabTitle displayName={displayName} isActive={isActive} isPreview={buffer.isPreview} />
      {readOnly && <LockIcon className="size-3 shrink-0 text-muted-foreground" />}
      {isDirtyEditor && !isActive && (
        <div
          className="size-2 shrink-0 rounded-full bg-primary"
          role="img"
          aria-label="Unsaved changes"
        />
      )}
    </Tab>
  )
}
