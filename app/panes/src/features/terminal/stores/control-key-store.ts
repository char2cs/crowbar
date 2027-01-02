import { create } from 'zustand'

interface ControlKeyState {
  heldFor: string | null
  toggle: (sessionId: string) => void
  release: (sessionId: string) => void
}

export const useControlKeyStore = create<ControlKeyState>((set) => ({
  heldFor: null,
  toggle: (sessionId) =>
    set((state) => ({ heldFor: state.heldFor === sessionId ? null : sessionId })),
  release: (sessionId) => set((state) => (state.heldFor === sessionId ? { heldFor: null } : state)),
}))
