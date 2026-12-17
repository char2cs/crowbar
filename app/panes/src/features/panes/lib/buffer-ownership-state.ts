import type { PaneGroup } from '@/features/panes/types/pane-group'
import type { ClosedBuffer } from '@/features/panes/types/closed-buffer'
import type { PaneContent } from '@/features/panes/types/pane-content'

export interface BufferOwnershipState {
  panes: Record<string, Pick<PaneGroup, 'editorTabIds'>>
  buffers: PaneContent[]
  closedBuffersHistory: ClosedBuffer[]
}
