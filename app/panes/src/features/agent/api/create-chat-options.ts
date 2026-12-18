import type { LandingChatPresentation } from '@/features/settings/lib/landing-chat-presentation'

export interface CreateChatOptions {
  id: string
  opId: string
  wsId: string
  provider: string
  parentId?: string
  surface?: LandingChatPresentation
}
