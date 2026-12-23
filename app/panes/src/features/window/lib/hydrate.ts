import type { WorkspaceLayoutRecord } from '@/lib/persistence/layout/workspace-layout-record'
import type { WorkspaceLayout } from '@/features/panes/types/layout/workspace-layout'
import {
  loadWindowPaneLayout,
  saveWorkspaceLayout,
  WINDOW_LAYOUT_VERSION,
} from '@/lib/persistence/layout/workspace-layout'
import { entityOf, entityStore, type EntityState } from '@/core/entities/entity/entity-store'
import { chatHostOf } from '@/lib/host/host-resolve'
import { isHostSynced } from '@/core/entities/selection/host-synced'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { restoreWindowPaneState } from '@/features/panes/lib/view/view-repair'
import {
  splitLegacyEditorContent,
  upgradeLegacyBuffers,
  validateLoadedBuffers,
} from '@/features/panes/lib/layout/persisted-layout'
import { getFirstLeafId } from '@/features/panes/lib/layout/pane-layout'
import { putDrafts } from '@/features/editor/documents/registry/draft-store'
import { restoreDocuments } from '@/features/editor/documents/open/restore-documents'
import { isDraftChatId } from '@/features/agent/lib/chat/draft-chat'

export async function hydrateWindowPaneLayout(): Promise<void> {
  const stored = await loadWindowPaneLayout()
  if (!isWorkspaceLayout(stored)) return
  const layout = await upgradeWindowPaneLayout(stored)
  if (layout !== stored) await saveWorkspaceLayout(layout)
  const restored = restoreWindowPaneState(layout)
  const adoptInto = getFirstLeafId(restored.stage)
  const before = new Set(restored.panes[adoptInto].editorTabIds)
  const { panes, buffers } = validateLoadedBuffers(
    { panes: restored.panes, buffers: layout.buffers ?? [] },
    { adoptInto, keepUnlisted: !layout.views },
  )
  if (panes[adoptInto].editorTabIds.some((id) => !before.has(id))) {
    panes[adoptInto] = { ...panes[adoptInto], editorOpen: true }
  }
  for (const [id, pane] of Object.entries(panes)) {
    if (isDraftChatId(pane.chatId)) panes[id] = { ...pane, workspaceId: null }
  }
  windowPaneStore.setState({
    ...restored,
    panes,
    activeProjectId: windowPaneStore.getState().activeProjectId,
    buffers,
  })
  restoreDocuments().catch((err: unknown) => console.error('Restoring documents failed:', err))
}

function isWorkspaceLayout(record: WorkspaceLayoutRecord | null): record is WorkspaceLayout {
  return record !== null && typeof record.panes === 'object' && record.panes !== null
}

async function upgradeWindowPaneLayout(layout: WorkspaceLayout): Promise<WorkspaceLayout> {
  const version = layout.version ?? 1
  if (version >= WINDOW_LAYOUT_VERSION) return layout
  const placed = version < 2 ? unplaceChatPanes(layout) : layout
  const buffers = placed.buffers && upgradeLegacyBuffers(placed.buffers)
  const split = splitLegacyEditorContent({ ...placed, buffers })
  await putDrafts(split.drafts)
  return { ...split.layout, version: WINDOW_LAYOUT_VERSION }
}

function unplaceChatPanes(layout: WorkspaceLayout): WorkspaceLayout {
  const panes: Record<string, PaneGroup> = {}
  for (const [id, pane] of Object.entries(layout.panes ?? {})) {
    panes[id] = { ...pane, workspaceId: pane.chatId ? pane.workspaceId || null : null }
  }
  return { ...layout, panes }
}

interface Restored {
  hostId: string
  chatId: string
  placed: Map<string, string>
  gone: Set<string>
}

function sortRestored(s: EntityState, { hostId, chatId, placed, gone }: Restored): void {
  if (entityOf(s, 'thread', hostId, chatId)) return void placed.set(chatId, chatId)
  if (!entityOf(s, 'chat', hostId, chatId)) gone.add(chatId)
}

function placeFrom(s: EntityState): void {
  const { panes, views } = windowPaneStore.getState()
  const placed = new Map<string, string>()
  const gone = new Set<string>()
  for (const pane of Object.values(panes)) {
    const inView = pane.viewId ? views[pane.viewId]?.projectId !== undefined : false
    const chatId = !pane.workspaceId && inView ? pane.chatId : null
    if (!chatId) continue
    const hostId = chatHostOf(chatId)
    if (hostId) sortRestored(s, { hostId, chatId, placed, gone })
  }
  if (placed.size > 0 || gone.size > 0) {
    windowPaneStore.getState().paneActions.placeRestoredMembers(placed, gone)
  }
}

export function placeRestoredPanesOnceSynced(): void {
  const now = entityStore.getState()
  if (isHostSynced(now, LOCAL_HOST.id)) return placeFrom(now)
  const stop = entityStore.subscribe((s) => {
    if (!isHostSynced(s, LOCAL_HOST.id)) return
    stop()
    placeFrom(s)
  })
}
