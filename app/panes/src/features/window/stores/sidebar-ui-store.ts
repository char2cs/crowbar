import { create } from 'zustand'
import { reportBackground } from '@/lib/errors/report'
import { loadSidebarUi, saveSidebarUi } from '@/lib/persistence/sidebar-ui'

interface SidebarUiState {
  collapsed: ReadonlySet<string>
  hostFilter: string
  lastProjectByHost: Readonly<Record<string, string>>
  toggleFold: (rowId: string) => void
  setHostFilter: (hostId: string) => void
  rememberHostProject: (hostId: string, projectId: string) => void
}

const SAVE_FAILED = 'Save the sidebar'

function save({ collapsed, hostFilter, lastProjectByHost }: SidebarUiState): void {
  const record = { collapsedChatRows: [...collapsed], hostFilter, lastProjectByHost }
  saveSidebarUi(record).catch((err: unknown) => reportBackground(err, { action: SAVE_FAILED }))
}

export const useSidebarUiStore = create<SidebarUiState>()((set, get) => {
  const change = (next: Partial<SidebarUiState>) => {
    set(next)
    save(get())
  }
  return {
    collapsed: new Set(),
    hostFilter: '',
    lastProjectByHost: {},
    toggleFold: (rowId) => {
      const collapsed = new Set(get().collapsed)
      if (!collapsed.delete(rowId)) collapsed.add(rowId)
      change({ collapsed })
    },
    setHostFilter: (hostFilter) => change({ hostFilter }),
    rememberHostProject: (hostId, projectId) => {
      if (get().lastProjectByHost[hostId] === projectId) return
      change({ lastProjectByHost: { ...get().lastProjectByHost, [hostId]: projectId } })
    },
  }
})

export async function hydrateSidebarUi(): Promise<void> {
  const saved = await loadSidebarUi()
  if (!saved) return
  useSidebarUiStore.setState({
    collapsed: new Set(saved.collapsedChatRows),
    hostFilter: saved.hostFilter ?? '',
    lastProjectByHost: saved.lastProjectByHost ?? {},
  })
}
