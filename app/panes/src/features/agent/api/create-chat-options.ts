import type { LandingChatPresentation } from '@/features/settings/lib/chat-presentation'

export interface CreateChatOptions {
  id: string
  opId: string
  wsId: string
  provider: string
  parentId?: string
  surface?: LandingChatPresentation
}
