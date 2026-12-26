import { create, type StoreApi } from 'zustand'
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

function toggled(ids: ReadonlySet<string>, id: string): ReadonlySet<string> {
  const next = new Set(ids)
  if (!next.delete(id)) next.add(id)
  return next
}

function remembered(state: SidebarUiState, hostId: string, projectId: string) {
  if (state.lastProjectByHost[hostId] === projectId) return state
  return { lastProjectByHost: { ...state.lastProjectByHost, [hostId]: projectId } }
}

function change(store: StoreApi<SidebarUiState>, next: Partial<SidebarUiState>): void {
  store.setState(next)
  const { collapsed, hostFilter, lastProjectByHost } = store.getState()
  const record = { collapsedChatRows: [...collapsed], hostFilter, lastProjectByHost }
  saveSidebarUi(record).catch((err: unknown) => reportBackground(err, { action: SAVE_FAILED }))
}

export const useSidebarUiStore = create<SidebarUiState>()((_set, get, store) => ({
  collapsed: new Set(),
  hostFilter: '',
  lastProjectByHost: {},
  toggleFold: (rowId) => change(store, { collapsed: toggled(get().collapsed, rowId) }),
  setHostFilter: (hostFilter) => change(store, { hostFilter }),
  rememberHostProject: (hostId, projectId) => change(store, remembered(get(), hostId, projectId)),
}))

export async function hydrateSidebarUi(): Promise<void> {
  const saved = await loadSidebarUi()
  if (!saved) return
  useSidebarUiStore.setState({
    collapsed: new Set(saved.collapsedChatRows),
    hostFilter: saved.hostFilter ?? '',
    lastProjectByHost: saved.lastProjectByHost ?? {},
  })
}
