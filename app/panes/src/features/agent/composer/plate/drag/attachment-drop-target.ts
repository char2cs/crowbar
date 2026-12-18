import { createContext } from 'react'
import type { UniqueIdentifier } from '@dnd-kit/core'
import type { DropLine } from '@/features/agent/composer/plate/move/drop-line'

export interface AttachmentDropTarget {
  id: UniqueIdentifier
  line: DropLine
}

export const AttachmentDropTargetContext = createContext<AttachmentDropTarget | null>(null)
