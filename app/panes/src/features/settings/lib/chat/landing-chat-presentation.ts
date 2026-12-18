import type { ChatPresentation } from '@/features/settings/lib/chat/chat-presentation'

export type LandingChatPresentation = Exclude<ChatPresentation, 'split'>
