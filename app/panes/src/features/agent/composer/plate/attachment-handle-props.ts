import type { DraggableAttributes } from '@dnd-kit/core'

export type AttachmentHandleProps = {
  ref: (node: HTMLElement | null) => void
} & Partial<DraggableAttributes> &
  Partial<Record<string, unknown>>
