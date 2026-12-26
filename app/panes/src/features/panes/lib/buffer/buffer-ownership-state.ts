import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import type { ClosedBuffer } from '@/features/panes/types/view/closed-buffer'
import type { PaneContent } from '@/features/panes/types/content/pane-content'

export interface BufferOwnershipState {
  panes: Record<string, Pick<PaneGroup, 'editorTabIds'>>
  buffers: PaneContent[]
  closedBuffersHistory: ClosedBuffer[]
}
