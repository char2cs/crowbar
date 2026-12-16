import { describe, expect, it } from 'vitest'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'

const recent = { path: '/a.ts', name: 'a.ts', lastOpenedAt: 5 }

describe('createWorkspaceStore', () => {
  it('starts every slice empty for the workspace', () => {
    const state = createWorkspaceStore('ws-1').getState()
    expect(state.workspaceId).toBe('ws-1')
    expect(state.recentFiles).toEqual([])
  })

  it('restores a saved snapshot over the slice defaults', () => {
    const state = createWorkspaceStore('ws-2', { recentFiles: [recent] }).getState()
    expect(state.recentFiles).toEqual([recent])
  })

  it('keeps stores of different workspaces independent', () => {
    const first = createWorkspaceStore('ws-1')
    const second = createWorkspaceStore('ws-2')
    first.getState().recentFilesActions.addRecentFile('/b.ts', 'b.ts')
    expect(first.getState().recentFiles).toHaveLength(1)
    expect(second.getState().recentFiles).toEqual([])
  })
})
