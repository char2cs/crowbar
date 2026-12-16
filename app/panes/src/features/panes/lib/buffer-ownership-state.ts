import type { PaneGroup } from '@/features/panes/types/pane'
import type { ClosedBuffer, PaneContent } from '@/features/panes/types/pane-content'

export interface BufferOwnershipState {
  panes: Record<string, Pick<PaneGroup, 'editorTabIds'>>
  buffers: PaneContent[]
  closedBuffersHistory: ClosedBuffer[]
}
