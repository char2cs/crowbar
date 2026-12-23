import { createStore } from 'zustand'
import type { ComposerSurface } from '@/features/agent/lib/selection/composer-surface'

export interface ChatSession {
  chatId: string | null
  active: boolean
  surface: ComposerSurface
  awaiting: boolean
}

export const chatSession = createStore<ChatSession>()(() => ({
  chatId: null,
  active: false,
  surface: 'pane',
  awaiting: false,
}))
