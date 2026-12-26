import { getDB } from '../idb/idb'
import type { WorkspaceLayoutRecord } from './workspace-layout-record'

const WINDOW_SESSION_ID = 'window'

export const WINDOW_LAYOUT_VERSION = 4

export async function saveWorkspaceLayout(layout: WorkspaceLayoutRecord): Promise<void> {
  const db = await getDB()
  await db.put('workspace-layout', {
    ...layout,
    workspaceId: WINDOW_SESSION_ID,
    version: WINDOW_LAYOUT_VERSION,
    updatedAt: Date.now(),
  })
}

export async function loadWindowPaneLayout(): Promise<WorkspaceLayoutRecord | null> {
  const db = await getDB()
  return (await db.get('workspace-layout', WINDOW_SESSION_ID)) ?? null
}
