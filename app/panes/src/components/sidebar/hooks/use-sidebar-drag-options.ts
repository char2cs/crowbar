import type { RefObject } from 'react'
import type { DropHandlers } from '@/components/sidebar/drop/drop-handlers'

export interface UseSidebarDragOptions extends DropHandlers {
  scrollRef: RefObject<HTMLElement | null>
  strip?(): HTMLElement | null
}
