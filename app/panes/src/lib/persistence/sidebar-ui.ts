import { getDB } from '@/lib/persistence/idb/idb'

export interface SidebarUi {
  collapsedRepos?: string[]
  collapsedWorkspaces?: string[]
  collapsedProjects?: string[]
  collapsedChatRows?: string[]
  activeTab?: string
  hostFilter?: string
  lastProjectByHost?: Record<string, string>
  updatedAt: number
}

const STORE = 'sidebar-ui'
const RECORD_KEY = 'global'

export async function saveSidebarUi(record: Omit<SidebarUi, 'updatedAt'>): Promise<void> {
  const db = await getDB()
  await db.put(STORE, { ...record, updatedAt: Date.now() }, RECORD_KEY)
}

export async function loadSidebarUi(): Promise<SidebarUi | undefined> {
  const db = await getDB()
  return db.get(STORE, RECORD_KEY)
}
