import { createStore } from 'zustand'
<<<<<<< HEAD:app/panes/src/entries/chat-pane/chat-session.ts
import type { ComposerSurface } from '@/features/agent/lib/selection/composer-surface'
import { NO_DRAFT, type DraftTarget } from '../document/draft-target'
=======
import type { ComposerSurface } from '@/features/agent/lib/selection/composer-surface'
import { NO_DRAFT, type DraftTarget } from './draft-target'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/entries/chat-session.ts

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
