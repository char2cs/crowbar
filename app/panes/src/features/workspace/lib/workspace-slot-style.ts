import type { WorkspaceSlotStyling } from '@/features/workspace/types/workspace-slot-styling'

export function activeSlotStyling(): WorkspaceSlotStyling {
  return { style: { display: 'contents' }, inert: false }
}

export function inactiveSlotStyling(): WorkspaceSlotStyling {
  return { style: { display: 'none' }, inert: true }
}
