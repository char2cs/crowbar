import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'

export interface CreateChatOptions {
  id: string
  opId: string
  wsId: string
  provider: string
  folderId?: string
  parentThreadId?: string
  surface?: LandingChatPresentation
}
