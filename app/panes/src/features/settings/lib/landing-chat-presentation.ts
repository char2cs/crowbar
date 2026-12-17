import type { ChatPresentation } from '@/features/settings/lib/chat-presentation'

export type LandingChatPresentation = Exclude<ChatPresentation, 'split'>
