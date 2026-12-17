import { create } from 'zustand'

interface WebviewRegistryState {
  created: Record<string, Promise<unknown>>
  register: (id: string, promise: Promise<unknown>) => void
  unregister: (id: string) => Promise<unknown> | undefined
  get: (id: string) => Promise<unknown> | undefined
}

export const useWebviewRegistryStore = create<WebviewRegistryState>((set, get) => ({
  created: {},
  register: (id, promise) => set((state) => ({ created: { ...state.created, [id]: promise } })),
  unregister: (id) => {
    const promise = get().created[id]
    set((state) => ({
      created: Object.fromEntries(Object.entries(state.created).filter(([key]) => key !== id)),
    }))
    return promise
  },
  get: (id) => get().created[id],
}))
