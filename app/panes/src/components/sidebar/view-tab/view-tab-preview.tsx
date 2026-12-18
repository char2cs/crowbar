import { XIcon } from '@phosphor-icons/react'
import { cn } from '@/lib/styling/class-names'
import { SidebarRow } from '@/components/sidebar/row/sidebar-row'
import type { SidebarRow as SidebarRowType } from '@/components/sidebar/types/sidebar-row'
import {
  TAB_ACTIVE,
  TAB_CLOSE,
  TAB_CLOSE_ICON_SIZE,
  TAB_FADE,
  TAB_SHELL,
} from '@/components/sidebar/view-tab/view-tab-classes'

const noop = () => {}

export function ViewTabPreview({ row, width }: { row: SidebarRowType; width: number }) {
  return (
    <div className={cn(TAB_SHELL, TAB_ACTIVE, 'shadow-md shadow-black/15')} style={{ width }}>
      <div className={cn('relative min-w-0 flex-1', TAB_FADE)}>
        <SidebarRow row={row} onOpen={noop} tab="tab" />
      </div>
      <span aria-hidden="true" className={TAB_CLOSE}>
        <XIcon size={TAB_CLOSE_ICON_SIZE} />
      </span>
    </div>
  )
}
