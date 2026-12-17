import type { PaneContent } from '@/features/panes/types/pane-content'

export interface TabMenuState {
  isOpen: boolean
  position: { x: number; y: number }
  buffer: PaneContent | null
}
