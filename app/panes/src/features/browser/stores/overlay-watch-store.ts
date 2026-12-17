import { create } from 'zustand'

interface OverlayWatchState {
  listeners: ReadonlySet<() => void>
  observer: MutationObserver | null
  subscribe: (notify: () => void) => () => void
}

function attachObserver(onMutate: () => void): MutationObserver {
  const observer = new MutationObserver(onMutate)
  observer.observe(document.body, { childList: true })
  return observer
}

function detachObserver(observer: MutationObserver | null): null {
  observer?.disconnect()
  return null
}

function withListener(listeners: ReadonlySet<() => void>, notify: () => void) {
  return new Set(listeners).add(notify)
}

function withoutListener(listeners: ReadonlySet<() => void>, notify: () => void) {
  const next = new Set(listeners)
  next.delete(notify)
  return next
}

export const useOverlayWatchStore = create<OverlayWatchState>((set, get) => {
  const notifyAll = () => get().listeners.forEach((listener) => listener())
  const release = (notify: () => void) => {
    const listeners = withoutListener(get().listeners, notify)
    const observer = listeners.size > 0 ? get().observer : detachObserver(get().observer)
    set({ listeners, observer })
  }
  const subscribe = (notify: () => void) => {
    const current = get()
    const listeners = withListener(current.listeners, notify)
    const observer = current.observer ?? attachObserver(notifyAll)
    set({ listeners, observer })
    return release.bind(null, notify)
  }
  return { listeners: new Set(), observer: null, subscribe }
})
