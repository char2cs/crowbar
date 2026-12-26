import type { RowActions } from '@/features/agent/transcript/rows/row-actions'

export const noRowActions: RowActions = {
  retry: () => {},
  edit: () => {},
  openTerminal: () => {},
  newConversation: () => {},
  openChat: () => {},
}
