import { create } from 'zustand'
import { createSelectors } from '@/lib/store/zustand-selectors'

interface SidebarState {
  activePath?: string
  updateActivePath: (path: string) => void
}

const useSidebarStoreBase = create<SidebarState>()((set) => ({
  activePath: undefined,
  updateActivePath: (path: string) => {
    set({ activePath: path })
  },
}))

export const useSidebarStore = createSelectors(useSidebarStoreBase)
