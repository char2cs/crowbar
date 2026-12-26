import { create } from 'zustand'

interface WebviewRegistryState {
  created: Record<string, Promise<unknown>>
  register: (id: string, promise: Promise<unknown>) => void
  unregister: (id: string) => Promise<unknown> | undefined
  get: (id: string) => Promise<unknown> | undefined
}

function omitKey<T>(record: Record<string, T>, id: string): Record<string, T> {
  return Object.fromEntries(Object.entries(record).filter(([key]) => key !== id))
}

export const useWebviewRegistryStore = create<WebviewRegistryState>((set, get) => ({
  created: {},
  register: (id, promise) => set((state) => ({ created: { ...state.created, [id]: promise } })),
  unregister: (id) => {
    const promise = get().created[id]
    set((state) => ({ created: omitKey(state.created, id) }))
    return promise
  },
  get: (id) => get().created[id],
}))
