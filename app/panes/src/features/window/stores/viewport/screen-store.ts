import { create } from 'zustand'

type Screen = 'chat' | 'ide'

const CHAT_SCREEN = 'chat'

interface ScreenState {
  screen: Screen
  chatListOpen: boolean
  filesOpen: boolean
  open: (screen: Exclude<Screen, typeof CHAT_SCREEN>) => void
  back: () => void
  setChatListOpen: (open: boolean) => void
  setFilesOpen: (open: boolean) => void
}

export const useScreenStore = create<ScreenState>()((set) => ({
  screen: CHAT_SCREEN,
  chatListOpen: false,
  filesOpen: false,
  open: (screen) => set({ screen, chatListOpen: false }),
  back: () => set((s) => (s.filesOpen ? { filesOpen: false } : { screen: CHAT_SCREEN })),
  setChatListOpen: (chatListOpen) => set({ chatListOpen }),
  setFilesOpen: (filesOpen) => set({ filesOpen }),
}))
