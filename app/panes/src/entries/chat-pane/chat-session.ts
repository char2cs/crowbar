import { createStore } from 'zustand'
import type { ComposerSurface } from '@/features/agent/lib/selection/composer-surface'
import { NO_DRAFT, type DraftTarget } from '../document/draft-target'

export interface ChatSession {
  chatId: string | null
  active: boolean
  surface: ComposerSurface
  awaiting: boolean
  draft: DraftTarget
}

export const chatSession = createStore<ChatSession>()(() => ({
  chatId: null,
  active: false,
  surface: 'pane',
  awaiting: false,
  draft: NO_DRAFT,
}))
