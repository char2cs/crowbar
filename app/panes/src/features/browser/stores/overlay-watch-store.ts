import { create } from 'zustand'

interface OverlayWatchState {
  listeners: Set<() => void>
  observer: MutationObserver | null
  subscribe: (notify: () => void) => () => void
}

export const useOverlayWatchStore = create<OverlayWatchState>((_set, get) => ({
  listeners: new Set(),
  observer: null,
  subscribe: (notify) => {
    const state = get()
    state.listeners.add(notify)
    if (!state.observer) {
      state.observer = new MutationObserver(() => state.listeners.forEach((l) => l()))
      state.observer.observe(document.body, { childList: true })
    }
    return () => {
      state.listeners.delete(notify)
      if (state.listeners.size > 0) return
      state.observer?.disconnect()
      state.observer = null
    }
  },
}))
