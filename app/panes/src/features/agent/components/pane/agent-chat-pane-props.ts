import type { ComposerSurface } from '@/features/agent/lib/selection/composer-surface'

export interface AgentChatPaneProps {
  chatId: string
  runnerId: string
  wsId: string
  paneId: string
  isActivePane: boolean
  isVisible: boolean
  belowOverlayHeader?: boolean
  draftSurface?: ComposerSurface
  onDismissDraft?(): void
  onDraftHeight?(height: number): void
}
