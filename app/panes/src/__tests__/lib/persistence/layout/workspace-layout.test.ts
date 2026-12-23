import { beforeEach, vi } from 'vitest'
import {
  saveWorkspaceLayout,
  WINDOW_LAYOUT_VERSION,
} from '@/lib/persistence/layout/workspace-layout'
import { loadWindowPaneLayout } from '@/lib/persistence/layout/workspace-layout'
import type { WorkspaceLayout } from '@/features/panes/types/layout/workspace-layout'
import { IDBFactory } from 'fake-indexeddb'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import { createLeaf } from '@/features/panes/lib/layout/pane-layout'

const WINDOW_SESSION_ID = 'window'

const mockLayout: WorkspaceLayout = {
  workspaceId: WINDOW_SESSION_ID,
  panes: {
    [ROOT_PANE_ID]: {
      id: ROOT_PANE_ID,
      type: 'group',
      chatId: null,
      runnerId: null,
      editorTabIds: [],
      activeEditorTabId: null,
      editorOpen: false,
      viewId: null,
    },
  },
  views: {},
  viewOrder: [],
  activeViewId: null,
  stage: createLeaf(ROOT_PANE_ID),
  bottomLayout: createLeaf('bottom-pane'),
  activePaneId: ROOT_PANE_ID,
  mostRecentActivePaneIds: [ROOT_PANE_ID],
  buffers: [],
  updatedAt: 1000,
}

beforeEach(() => {
  vi.stubGlobal('indexedDB', new IDBFactory())
})

describe('window pane layout persistence', () => {
  it('saves and loads layout round-trip', async () => {
    await saveWorkspaceLayout(mockLayout)
    const loaded = await loadWindowPaneLayout()
    expect(loaded?.activePaneId).toBe(ROOT_PANE_ID)
    expect(loaded?.version).toBe(WINDOW_LAYOUT_VERSION)
  })

  it('returns null when nothing has been saved yet', async () => {
    const loaded = await loadWindowPaneLayout()
    expect(loaded).toBeNull()
  })
})
