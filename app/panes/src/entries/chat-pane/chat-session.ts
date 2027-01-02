import { createStore } from 'zustand'
import type { ComposerSurface } from '@/features/agent/lib/selection/composer-surface'

export interface ChatSession {
  chatId: string | null
  seat: number
  active: boolean
  surface: ComposerSurface
  awaiting: boolean
  empty?: boolean
}

export const chatSession = createStore<ChatSession>()(() => ({
  chatId: null,
  seat: 0,
  active: false,
  surface: 'pane',
  awaiting: false,
}))
