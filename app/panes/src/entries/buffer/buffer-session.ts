import { createStore } from 'zustand'

export interface BufferSession {
  chatId: string | null
  saved: unknown
  active: boolean
  readOnlyReason: string | null
}

export const bufferSession = createStore<BufferSession>()(() => ({
  chatId: null,
  saved: null,
  active: false,
  readOnlyReason: null,
}))
