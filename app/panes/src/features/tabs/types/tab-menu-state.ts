import type { PaneContent } from '@/features/panes/types/content/pane-content'

export interface TabMenuState {
  isOpen: boolean
  position: { x: number; y: number }
  buffer: PaneContent | null
}
